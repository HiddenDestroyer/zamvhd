// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// +build !go1.7

package pq

import "crypto/tls"

// Renegotiation is not supported by crypto/tls until Go 1.7.
func sslRenegotiation(*tls.Config) {}
