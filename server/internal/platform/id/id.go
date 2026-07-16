// Package id generates opaque identifiers. It lives in platform (not domain) so
// the domain stays free of randomness/I/O; the interface layer mints an ID and
// passes it in on a command.
package id

import (
	"crypto/rand"
	"fmt"
)

// New returns a random RFC-4122 version-4 UUID string.
func New() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand should never fail; if it does, there is nothing sane to do.
		panic(fmt.Sprintf("id: rand.Read: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
