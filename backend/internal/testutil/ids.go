package testutil

import (
	"crypto/rand"
	"encoding/binary"
	"sync/atomic"

	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

var counter atomic.Int32

func init() {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	counter.Store(1_000_000_000 + int32(binary.BigEndian.Uint32(b[:])%500_000_000))
}

// NewID is used only in test fixtures, outside the sequence's normal range.
func NewID() s.ID { return s.ID(counter.Add(1)) }
