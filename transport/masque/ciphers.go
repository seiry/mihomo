package masque

import (
	_ "unsafe"

	"github.com/metacubex/tls"
)

//go:linkname defaultCipherSuitesTLS13 github.com/metacubex/tls.defaultCipherSuitesTLS13
var defaultCipherSuitesTLS13 []uint16

//go:linkname defaultCipherSuitesTLS13NoAES github.com/metacubex/tls.defaultCipherSuitesTLS13NoAES
var defaultCipherSuitesTLS13NoAES []uint16

func init() {
	// Force AES-GCM exclusively to take advantage of ARMv8/x86 hardware cryptography instructions
	// and eliminate pure-software ChaCha20 calculation overhead.
	defaultCipherSuitesTLS13 = []uint16{
		tls.TLS_AES_128_GCM_SHA256,
		tls.TLS_AES_256_GCM_SHA384,
	}
	defaultCipherSuitesTLS13NoAES = []uint16{
		tls.TLS_AES_128_GCM_SHA256,
		tls.TLS_AES_256_GCM_SHA384,
	}
}
