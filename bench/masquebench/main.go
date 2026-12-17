package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
	"github.com/metacubex/mihomo/transport/masque"
	"github.com/metacubex/mihomo/transport/tuic/common"

	connectip "github.com/metacubex/connect-ip-go"
	"github.com/metacubex/http"
	"github.com/metacubex/quic-go"
	"github.com/metacubex/quic-go/http3"
	"github.com/metacubex/tls"
	"golang.org/x/sys/unix"
)

const (
	tunName     = "mtun0"
	remoteAddr  = "10.9.9.9"
	clientAddr  = "172.16.0.2"
	downPort    = 18080
	upPort      = 18081
	pubKeyFile  = "server.pub"
	payloadSize = 1 << 20
)

var tunMTU = 1280

const (
	tunnelOverhead    = 56
	minServerPacket   = 1400
	maxQUICPacketSize = 1452
)

func serverPacketSize() uint16 {
	size := tunMTU + tunnelOverhead
	if size < minServerPacket {
		size = minServerPacket
	}
	if size > maxQUICPacketSize {
		size = maxQUICPacketSize
	}
	return uint16(size)
}

func main() {
	mode := flag.String("mode", "", "server | client")
	listen := flag.String("listen", "127.0.0.1:4433", "server udp address")
	dir := flag.String("dir", ".", "directory for the server public key")
	duration := flag.Duration("t", 20*time.Second, "client transfer duration")
	direction := flag.String("dir-traffic", "down", "down | up")
	conns := flag.Int("c", 1, "parallel tcp connections")
	stack := flag.String("stack", "mips", "ip-stack mode: mips | gvisor")
	cpuProfile := flag.String("cpuprofile", "", "client cpu profile path")
	cc := flag.String("cc", "", "quic congestion controller")
	serverCC := flag.String("server-cc", "", "server quic congestion controller")
	flag.BoolVar(&verifyDownload, "verify", false, "check every downloaded byte against the server pattern")
	flag.IntVar(&tunMTU, "mtu", tunMTU, "inner MTU of the server TUN and the client stack")
	flag.StringVar(&tracePath, "trace", "", "write a 2 s execution trace taken 5 s into the transfer")
	flag.Parse()

	log.SetLevel(log.SILENT)
	switch *mode {
	case "server":
		must(runServer(*listen, *dir, *serverCC))
	case "client":
		must(runClient(*listen, *dir, *duration, *direction, *conns, *stack, *cpuProfile, *cc))
	default:
		flag.Usage()
		os.Exit(2)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func runServer(listen, dir, serverCC string) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	cert, err := masque.GenerateCert(key)
	if err != nil {
		return err
	}
	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dir+"/"+pubKeyFile, []byte(base64.StdEncoding.EncodeToString(pub)), 0o644); err != nil {
		return err
	}

	tun, err := openTun(tunName)
	if err != nil {
		return err
	}
	for _, args := range [][]string{
		{"link", "set", tunName, "mtu", fmt.Sprint(tunMTU), "up"},
		{"addr", "add", remoteAddr + "/32", "dev", tunName},
		{"route", "add", clientAddr + "/32", "dev", tunName},
	} {
		if out, err := exec.Command("ip", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("ip %v: %v: %s", args, err, out)
		}
	}
	_ = os.WriteFile("/proc/sys/net/ipv4/conf/all/rp_filter", []byte("0"), 0o644)
	_ = os.WriteFile("/proc/sys/net/ipv4/conf/"+tunName+"/rp_filter", []byte("0"), 0o644)

	go serveTCP(remoteAddr, downPort, sendForever)
	go serveTCP(remoteAddr, upPort, func(c net.Conn) { _, _ = io.Copy(io.Discard, c) })

	var current atomic.Pointer[connectip.Conn]
	var tunPkts, writeErrs, icmps, fromClient atomic.Int64
	var quicConn atomic.Pointer[quic.Conn]
	go func() {
		var last quic.ConnectionStats
		for range time.Tick(5 * time.Second) {
			c := quicConn.Load()
			if c == nil {
				continue
			}
			st := c.ConnectionStats()
			fmt.Printf("stats tun_out=%d write_err=%d icmp=%d from_client=%d quic_sent=%d quic_lost=%d srtt=%v %s\n",
				tunPkts.Load(), writeErrs.Load(), icmps.Load(), fromClient.Load(),
				st.PacketsSent-last.PacketsSent, st.PacketsLost-last.PacketsLost, st.SmoothedRTT, serverExtra())
			last = st
		}
	}()
	go func() {
		buf := make([]byte, 65536)
		for {
			n, err := unix.Read(tun, buf)
			if err != nil {
				fmt.Fprintln(os.Stderr, "tun read:", err)
				os.Exit(1)
			}
			c := current.Load()
			if c == nil {
				continue
			}
			tunPkts.Add(1)
			icmp, err := c.WritePacket(buf[:n])
			if err != nil {
				writeErrs.Add(1)
			}
			if len(icmp) > 0 {
				icmps.Add(1)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&connectip.Proxy{}).Proxy(w, nil)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		err = conn.AdvertiseRoute(r.Context(), []connectip.IPRoute{{
			StartIP: netip.AddrFrom4([4]byte{}),
			EndIP:   netip.AddrFrom4([4]byte{255, 255, 255, 255}),
		}})
		if err != nil {
			return
		}
		current.Store(conn)
		for {
			pkt, err := conn.ReadPacket()
			if err != nil {
				current.CompareAndSwap(conn, nil)
				return
			}
			fromClient.Add(1)
			_, _ = unix.Write(tun, pkt)
		}
	})
	srv := &http3.Server{
		Handler:         mux,
		EnableDatagrams: true,
		AdditionalSettings: map[uint64]uint64{
			0x276: 1,
		},
	}
	tlsConf := http3.ConfigureTLSConfig(&tls.Config{
		Certificates: []tls.Certificate{{Certificate: cert, PrivateKey: key}},
	})
	ln, err := quic.ListenAddrEarly(listen, tlsConf, &quic.Config{EnableDatagrams: true, KeepAlivePeriod: 30 * time.Second, InitialPacketSize: serverPacketSize()})
	if err != nil {
		return err
	}
	fmt.Println("server ready on", listen)
	for {
		conn, err := ln.Accept(context.Background())
		if err != nil {
			return err
		}
		quicConn.Store(conn)
		if serverCC != "" {
			common.SetCongestionController(conn, serverCC, 0, "")
		}
		go func() { _ = srv.ServeQUICConn(conn) }()
	}
}

func serveTCP(addr string, port int, handle func(net.Conn)) {
	ln, err := net.Listen("tcp", net.JoinHostPort(addr, fmt.Sprint(port)))
	must(err)
	for {
		c, err := ln.Accept()
		must(err)
		go func() {
			defer c.Close()
			handle(c)
		}()
	}
}

const patternPeriod = 251

func patternByte(position int64) byte { return byte(position % patternPeriod) }

func sendForever(c net.Conn) {
	pattern := make([]byte, payloadSize+patternPeriod)
	for i := range pattern {
		pattern[i] = patternByte(int64(i))
	}
	var position int64
	for {
		offset := position % patternPeriod
		n, err := c.Write(pattern[offset : offset+payloadSize])
		position += int64(n)
		if err != nil {
			return
		}
	}
}

type verifyConn struct {
	net.Conn
	position   int64
	mismatches *atomic.Int64
}

func (c *verifyConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	for i := 0; i < n; i++ {
		if b[i] != patternByte(c.position+int64(i)) {
			c.mismatches.Add(1)
		}
	}
	c.position += int64(n)
	return n, err
}

func openTun(name string) (int, error) {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	var ifr [unix.IFNAMSIZ + 64]byte
	copy(ifr[:], name)
	*(*uint16)(unsafe.Pointer(&ifr[unix.IFNAMSIZ])) = unix.IFF_TUN | unix.IFF_NO_PI
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.TUNSETIFF), uintptr(unsafe.Pointer(&ifr[0]))); errno != 0 {
		return -1, errno
	}
	return fd, nil
}

type result struct {
	Stack      string           `json:"stack"`
	Direction  string           `json:"direction"`
	Conns      int              `json:"conns"`
	Procs      int              `json:"procs"`
	Seconds    float64          `json:"seconds"`
	Bytes      int64            `json:"bytes"`
	Mbps       float64          `json:"mbps"`
	CPUSeconds float64          `json:"cpu_seconds"`
	SysSeconds float64          `json:"cpu_sys_seconds"`
	Verified   bool             `json:"verified,omitempty"`
	Mismatches int64            `json:"mismatches,omitempty"`
	CPUPerMB   float64          `json:"cpu_ms_per_mb"`
	CPUUtil    float64          `json:"cpu_util"`
	Extra      map[string]int64 `json:"extra,omitempty"`
}

var verifyDownload bool

var tracePath string

const (
	traceDelay  = 5 * time.Second
	traceLength = 2 * time.Second
)

func traceWindow() {
	time.Sleep(traceDelay)
	f, err := os.Create(tracePath)
	if err != nil {
		return
	}
	defer f.Close()
	if trace.Start(f) != nil {
		return
	}
	time.Sleep(traceLength)
	trace.Stop()
}

var downloadMismatches atomic.Int64

var extraStats = func() map[string]int64 { return nil }

var serverExtra = func() string { return "" }

func runClient(server, dir string, duration time.Duration, direction string, conns int, stack, cpuProfile, cc string) error {
	pub, err := os.ReadFile(dir + "/" + pubKeyFile)
	if err != nil {
		return err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	host, port, err := net.SplitHostPort(server)
	if err != nil {
		return err
	}
	var portNum int
	_, _ = fmt.Sscan(port, &portNum)

	m, err := outbound.NewMasque(outbound.MasqueOption{
		Name:                 "bench",
		Server:               host,
		Port:                 portNum,
		PrivateKey:           base64.StdEncoding.EncodeToString(der),
		PublicKey:            string(pub),
		Ip:                   clientAddr + "/32",
		MTU:                  tunMTU,
		UDP:                  true,
		CongestionController: cc,
		IPStack:              outbound.IPStackOption{Mode: stack},
	})
	if err != nil {
		return err
	}
	defer m.Close()

	dstPort := uint16(downPort)
	if direction == "up" {
		dstPort = upPort
	}
	meta := &C.Metadata{NetWork: C.TCP, DstIP: netip.MustParseAddr(remoteAddr), DstPort: dstPort}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	opened := make([]net.Conn, 0, conns)
	for i := 0; i < conns; i++ {
		c, err := m.DialContext(ctx, meta)
		if err != nil {
			return fmt.Errorf("dial: %w", err)
		}
		var nc net.Conn = c
		if verifyDownload {
			nc = &verifyConn{Conn: c, mismatches: &downloadMismatches}
		}
		opened = append(opened, nc)
	}

	warmup(opened, direction)
	extraBefore := extraStats()

	if tracePath != "" {
		go traceWindow()
	}
	if cpuProfile != "" {
		f, err := os.Create(cpuProfile)
		if err != nil {
			return err
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer func() {
			pprof.StopCPUProfile()
			_ = f.Close()
		}()
	}

	var total atomic.Int64
	deadline := time.Now().Add(duration)
	before, sysBefore := cpuTime()
	start := time.Now()
	var wg sync.WaitGroup
	for _, c := range opened {
		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			_ = c.SetDeadline(deadline)
			buf := make([]byte, 32*1024)
			for {
				var n int
				var err error
				if direction == "up" {
					n, err = c.Write(buf)
				} else {
					n, err = c.Read(buf)
				}
				total.Add(int64(n))
				if err != nil {
					return
				}
			}
		}(c)
	}
	wg.Wait()
	elapsed := time.Since(start).Seconds()
	after, sysAfter := cpuTime()
	cpu := after - before
	for _, c := range opened {
		_ = c.Close()
	}

	b := total.Load()
	mb := float64(b) / 1e6
	r := result{
		Stack:      stack,
		Direction:  direction,
		Conns:      conns,
		Procs:      runtime.GOMAXPROCS(0),
		Seconds:    elapsed,
		Bytes:      b,
		Mbps:       float64(b) * 8 / elapsed / 1e6,
		CPUSeconds: cpu,
		SysSeconds: sysAfter - sysBefore,
		Verified:   verifyDownload,
		Mismatches: downloadMismatches.Load(),
		CPUPerMB:   cpu * 1000 / mb,
		CPUUtil:    cpu / elapsed,
		Extra:      diffStats(extraBefore, extraStats()),
	}
	return json.NewEncoder(os.Stdout).Encode(r)
}

func warmup(conns []net.Conn, direction string) {
	buf := make([]byte, 32*1024)
	end := time.Now().Add(2 * time.Second)
	for _, c := range conns {
		for time.Now().Before(end) {
			var err error
			if direction == "up" {
				_, err = c.Write(buf)
			} else {
				_, err = c.Read(buf)
			}
			must(err)
		}
	}
}

func cpuTime() (total, sys float64) {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano()).Seconds(), time.Duration(ru.Stime.Nano()).Seconds()
}

func diffStats(before, after map[string]int64) map[string]int64 {
	if after == nil {
		return nil
	}
	out := make(map[string]int64, len(after))
	for k, v := range after {
		if strings.HasSuffix(k, "_max") {
			out[k] = v
			continue
		}
		out[k] = v - before[k]
	}
	return out
}
