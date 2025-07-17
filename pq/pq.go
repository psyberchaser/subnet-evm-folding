package pq

import (
	"encoding/binary"
	"math/rand"
)

// Encode converts a 384-D float vector into a 64-byte code.
// vec must be exactly len==384.
func Encode(vec [384]float32) [64]byte {
	var code [64]byte
	for sub := 0; sub < 64; sub++ {
		best, bestDist := 0, float32(1e30)
		for c := 0; c < 256; c++ {
			d := l2(vec[sub*6:(sub+1)*6], CodebooksV1[sub][c][:])
			if d < bestDist {
				best, bestDist = c, d
			}
		}
		code[sub] = byte(best) // 0-255 fits in 1 byte
	}
	return code
}

// Distance between two codes (symmetric): brute-force lookup.
func Distance(a, b [64]byte) int {
	dist := 0
	for i := 0; i < 64; i++ {
		if a[i] != b[i] {
			dist++
		}
	}
	return dist
}

// helper – squared L2.
func l2(a, b []float32) float32 {
	var s float32
	for i := 0; i < len(a); i++ {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

// Helper function to be written (can be placed in the pq package)
func GenerateVectorFromSeed(seed [32]byte) [384]float32 {
	// A simple, deterministic way to generate a vector for the PoC.
	// e.g., use the seed to initialize a random number generator.
	var vec [384]float32
	r := rand.New(rand.NewSource(int64(binary.BigEndian.Uint64(seed[:8]))))
	for i := 0; i < 384; i++ {
		vec[i] = r.Float32()
	}
	return vec
} 