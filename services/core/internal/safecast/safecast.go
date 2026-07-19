package safecast

import (
	"errors"
	"math"
	"strconv"
)

var ErrOutOfRange = errors.New("integer conversion out of range")

type fromIntTarget interface {
	int32 | uint16 | uint32 | uint64
}

type fromUint64Target interface {
	int32 | int | int64
}

type fromInt64Target interface {
	uint64
}

func FromInt[T fromIntTarget](value int) (T, error) {
	var zero T
	wide := int64(value)
	switch any(zero).(type) {
	case int32:
		if wide < math.MinInt32 || wide > math.MaxInt32 {
			return zero, ErrOutOfRange
		}
	case uint16:
		if wide < 0 || wide > math.MaxUint16 {
			return zero, ErrOutOfRange
		}
	case uint32:
		if wide < 0 || wide > math.MaxUint32 {
			return zero, ErrOutOfRange
		}
	case uint64:
		if wide < 0 {
			return zero, ErrOutOfRange
		}
	}
	return T(value), nil
}

func FromUint64[T fromUint64Target](value uint64) (T, error) {
	var zero T
	maximum := uint64(math.MaxInt64)
	switch any(zero).(type) {
	case int32:
		maximum = math.MaxInt32
	case int:
		if strconv.IntSize == 32 {
			maximum = math.MaxInt32
		}
	}
	if value > maximum {
		return zero, ErrOutOfRange
	}
	return T(value), nil
}

func FromInt64[T fromInt64Target](value int64) (T, error) {
	var zero T
	if value < 0 {
		return zero, ErrOutOfRange
	}
	return T(value), nil
}
