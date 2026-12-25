// Package id generates Snowflake-like identifiers that are safe to serialize as JSON strings.
package id

import (
	"crypto/rand"
	"encoding/binary"
	"strconv"
	"sync"
	"time"
)

/**
 * Generator creates Snowflake-like IDs with state scoped to a single instance.
 * Per-instance state avoids global mutable state and keeps generator behavior testable.
 */
type Generator struct {
	mu   sync.Mutex
	last int64
	seq  int64
}

/**
 * NewGenerator creates an ID generator.
 */
func NewGenerator() *Generator {
	return &Generator{}
}

/**
 * NewString returns a decimal-string Snowflake-like ID (time + random/seq bits).
 * Strings are used on the wire so client JavaScript never loses precision as it would with a JSON number.
 */
func (g *Generator) NewString() string {
	return strconv.FormatInt(g.NewInt64(), 10)
}

/**
 * nextRandom10 returns a 10-bit random integer to reduce ID collisions across processes.
 */
func nextRandom10() int64 {
	var b [2]byte
	_, _ = rand.Read(b[:])
	return int64(binary.BigEndian.Uint16(b[:]) & 0x3ff)
}

/**
 * NewInt64 returns a Snowflake-like 64-bit integer ID (time + seq + random bits).
 */
func (g *Generator) NewInt64() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()
	if now == g.last {
		g.seq = (g.seq + 1) & 0xfff
	} else {
		g.last = now
		var b [2]byte
		_, _ = rand.Read(b[:])
		g.seq = int64(binary.BigEndian.Uint16(b[:])) & 0xfff
	}
	return (now << 22) | (g.seq << 10) | nextRandom10()
}
