package generation

import (
	"crypto/rand"
	"encoding/binary"
	"math"
	"time"
)

func RandomSeed() int64 {
	var buffer [8]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return time.Now().UnixNano() & math.MaxInt64
	}
	seed := int64(binary.LittleEndian.Uint64(buffer[:]) & math.MaxInt64)
	if seed == 0 {
		return 1
	}
	return seed
}
