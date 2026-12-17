# masquebench: MASQUE (connect-ip) download benchmark

Evidence for the DATAGRAM receive queue drops in `metacubex/quic-go` that collapse `masque` outbound
throughput as soon as the path has any RTT. The fix is the `perf/masque-datagram-queues` branch of
`seiry/quic-go` (four commits: queues 512/512, unprocessed packet queue 1024, no second payload copy, several
DATAGRAM frames per packet).

`main.go` runs the real mihomo client (`outbound.NewMasque`, `ip-stack: mips`) against an HTTP/3 connect-ip
server built from the same quic-go. The server bridges IP packets into a Linux TUN (`mtun0`), where the
kernel's TCP on `10.9.9.9:80` streams data, so the far end behaves like a real server. The client downloads
for `-t` and prints one JSON line: Mbit/s, process CPU ms per MB, and (with `-tags exp`) drop counters.

## Test bed

- **client**: Intel N5105 router (ImmortalWrt), `taskset -c 2,3`, run as `nobody`, 20 s per run,
  `-cpuprofile` on every run. Inner MTU 1280.
- **server**: Celeron J3455 NAS on the same gigabit switch, `-server-cc bbr`, built with the enlarged queues so
  the server never drops. `txqueuelen 10000` on `mtun0` and `tcp_wmem` max 16 MB (`scripts/srv.sh start`).
- **RTT**: `netem` on the NAS for UDP from port 4433 to the router only (`scripts/srv.sh delay <ms>`).
- **counters** read around every run: server kernel TCP `RetransSegs` (inner TCP retransmits), server TUN
  drops, server QUIC declared losses, and on instrumented clients the HTTP/3 stream queue, connection DATAGRAM
  queue and unprocessed packet queue drops (`counters/*.patch`, `counters/stats_exp.go`).

## Build

```sh
# upstream client (no counters)
GOOS=linux GOARCH=amd64 go build -tags with_gvisor -o mb-orig ./bench/masquebench

# fixed client: point quic-go at the fix branch
go mod edit -replace github.com/metacubex/quic-go=../quic-go   # seiry/quic-go, perf/masque-datagram-queues
GOOS=linux GOARCH=amd64 go build -tags with_gvisor -o mb-fix ./bench/masquebench

# drop counters: apply counters/quic-go-counters.patch (and mipstack-counters.patch) to the replaced
# modules, copy counters/stats_exp.go next to main.go and add -tags exp
```

## Run

```sh
# server (root, Linux)
./mb-srv -mode server -listen 0.0.0.0:4433 -dir . -server-cc bbr
# client: copy the server's server.pub into -dir first
taskset -c 2,3 ./mb-fix -mode client -listen <server>:4433 -dir . -t 20s -cpuprofile prof.pprof
```

`evidence/n5105/scripts/round.sh` and `srv.sh` are the exact drivers used (they hold this bed's hosts and
paths); `r19.sh` is the upstream comparison.

## Data

[`N5105-LOG.md`](N5105-LOG.md) is the full log. The rounds that concern the four quic-go commits:

- **Round 0/1**: upstream quic-go + counters (`base`) against the four commits + counters (`fix`).
  Raw: `evidence/n5105/runs/prof-{base,fix}-*.pprof`, `out-{base,fix}-*.json`, `r1/`, `r1.txt`.
- **Round 13**: unmodified upstream mihomo `148bb6b3` (`orig`) against our full client. Raw:
  `evidence/n5105/runs/r19.txt` and `r19{o,c,b}*/` (JSON and CPU profile per run; profiles open without the
  binary).

The log also describes later client-side experiments (GRO, ACK piggybacking, mipstack changes); their raw data,
the analysis notes and the experiment repository are not part of this branch.
