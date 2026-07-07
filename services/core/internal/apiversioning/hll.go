package apiversioning

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"math"
	"math/bits"
)

const (
	compatibilityHLLPrecision = 10
	compatibilityHLLRegisters = 1 << compatibilityHLLPrecision
)

var compatibilityHLLMagic = []byte{'Z', 'H', 'L', 'L', '1'}

type CompatibilityHLLSketch struct {
	registers [compatibilityHLLRegisters]byte
}

func NewCompatibilityHLLSketch() *CompatibilityHLLSketch {
	return &CompatibilityHLLSketch{}
}

func (s *CompatibilityHLLSketch) Add(value string) {
	if s == nil || value == "" {
		return
	}
	hash := fnv.New64a()
	_, _ = hash.Write([]byte("zapna:v2-050:compatibility-hll:"))
	_, _ = hash.Write([]byte(value))
	sum := hash.Sum64()
	index := sum & (compatibilityHLLRegisters - 1)
	remaining := sum >> compatibilityHLLPrecision
	rank := bits.LeadingZeros64(remaining) - compatibilityHLLPrecision + 1
	if rank < 1 {
		rank = 1
	}
	if rank > 64-compatibilityHLLPrecision+1 {
		rank = 64 - compatibilityHLLPrecision + 1
	}
	if byte(rank) > s.registers[index] {
		s.registers[index] = byte(rank)
	}
}

func (s *CompatibilityHLLSketch) Merge(other *CompatibilityHLLSketch) {
	if s == nil || other == nil {
		return
	}
	for i, value := range other.registers {
		if value > s.registers[i] {
			s.registers[i] = value
		}
	}
}

func (s *CompatibilityHLLSketch) Cardinality() int64 {
	if s == nil {
		return 0
	}
	m := float64(compatibilityHLLRegisters)
	alpha := 0.7213 / (1 + 1.079/m)
	sum := 0.0
	zeros := 0
	for _, register := range s.registers {
		if register == 0 {
			zeros++
		}
		sum += math.Pow(2, -float64(register))
	}
	estimate := alpha * m * m / sum
	if estimate <= 2.5*m && zeros > 0 {
		estimate = m * math.Log(m/float64(zeros))
	}
	if estimate < 0 {
		return 0
	}
	return int64(math.Round(estimate))
}

func (s *CompatibilityHLLSketch) MarshalBinary() []byte {
	if s == nil {
		return nil
	}
	body := make([]byte, 0, len(compatibilityHLLMagic)+1+compatibilityHLLRegisters)
	body = append(body, compatibilityHLLMagic...)
	body = append(body, byte(compatibilityHLLPrecision))
	body = append(body, s.registers[:]...)
	return body
}

func CompatibilityHLLFromBinary(body []byte) (*CompatibilityHLLSketch, error) {
	if len(body) == 0 {
		return NewCompatibilityHLLSketch(), nil
	}
	if len(body) != len(compatibilityHLLMagic)+1+compatibilityHLLRegisters {
		return nil, errors.New("compatibility HLL sketch has invalid length")
	}
	if string(body[:len(compatibilityHLLMagic)]) != string(compatibilityHLLMagic) || body[len(compatibilityHLLMagic)] != compatibilityHLLPrecision {
		return nil, errors.New("compatibility HLL sketch has invalid header")
	}
	sketch := NewCompatibilityHLLSketch()
	copy(sketch.registers[:], body[len(compatibilityHLLMagic)+1:])
	return sketch, nil
}

func CompatibilityHLLCardinality(body []byte) int64 {
	sketch, err := CompatibilityHLLFromBinary(body)
	if err != nil {
		return 0
	}
	return sketch.Cardinality()
}

func MergeCompatibilityHLLSketches(sketches ...[]byte) ([]byte, int64) {
	merged := NewCompatibilityHLLSketch()
	for _, body := range sketches {
		sketch, err := CompatibilityHLLFromBinary(body)
		if err != nil {
			continue
		}
		merged.Merge(sketch)
	}
	return merged.MarshalBinary(), merged.Cardinality()
}

func compatibilityHLLFingerprint(body []byte) uint64 {
	hash := fnv.New64a()
	_, _ = hash.Write(body)
	return binary.BigEndian.Uint64(hash.Sum(nil))
}
