package safecast

import (
	"errors"
	"math"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestNamedDestinationTypesAreRejectedAtCompileTime(t *testing.T) {
	t.Helper()
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate safecast package")
	}
	command := exec.Command("go", "test", "./testdata/namedtarget")
	command.Dir = filepath.Dir(sourceFile)
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatalf("named destination unexpectedly compiled:\n%s", output)
	}
	if !strings.Contains(string(output), "Port does not satisfy") {
		t.Fatalf("unexpected compiler failure:\n%s", output)
	}
}

func TestFromIntChecksEverySupportedTargetBoundary(t *testing.T) {
	assertIntConversion[int32](t, math.MinInt32, math.MinInt32)
	assertIntConversion[int32](t, math.MaxInt32, math.MaxInt32)
	assertIntConversion[uint16](t, 0, 0)
	assertIntConversion[uint16](t, math.MaxUint16, math.MaxUint16)
	assertIntConversion[uint32](t, 0, 0)
	assertIntConversion[uint32](t, math.MaxUint32, math.MaxUint32)
	assertIntConversion[uint64](t, 0, 0)
	assertIntConversion[uint64](t, math.MaxInt, math.MaxInt)

	for _, test := range []struct {
		name string
		run  func() error
	}{
		{name: "negative to uint16", run: func() error { _, err := FromInt[uint16](-1); return err }},
		{name: "uint16 overflow", run: func() error { _, err := FromInt[uint16](math.MaxUint16 + 1); return err }},
		{name: "negative to uint32", run: func() error { _, err := FromInt[uint32](-1); return err }},
		{name: "negative to uint64", run: func() error { _, err := FromInt[uint64](-1); return err }},
		{name: "int32 underflow", run: func() error { _, err := FromInt[int32](math.MinInt32 - 1); return err }},
		{name: "int32 overflow", run: func() error { _, err := FromInt[int32](math.MaxInt32 + 1); return err }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); !errors.Is(err, ErrOutOfRange) {
				t.Fatalf("error = %v, want ErrOutOfRange", err)
			}
		})
	}
	if strconv.IntSize == 64 {
		overflow, err := strconv.Atoi("4294967296")
		if err != nil {
			t.Fatalf("parse uint32 overflow fixture: %v", err)
		}
		if _, err := FromInt[uint32](overflow); !errors.Is(err, ErrOutOfRange) {
			t.Fatalf("uint32 overflow error = %v, want ErrOutOfRange", err)
		}
	}
}

func TestFromUint64ChecksSignedTargetBoundaries(t *testing.T) {
	maxInt := uint64(math.MaxInt64)
	if strconv.IntSize == 32 {
		maxInt = math.MaxInt32
	}
	assertUint64Conversion[int32](t, math.MaxInt32, math.MaxInt32)
	if strconv.IntSize == 32 {
		assertUint64Conversion[int](t, maxInt, math.MaxInt32)
	} else {
		assertUint64Conversion[int](t, maxInt, math.MaxInt)
	}
	assertUint64Conversion[int64](t, math.MaxInt64, math.MaxInt64)

	if _, err := FromUint64[int32](uint64(math.MaxInt32) + 1); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("int32 overflow error = %v, want ErrOutOfRange", err)
	}
	if _, err := FromUint64[int](maxInt + 1); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("int overflow error = %v, want ErrOutOfRange", err)
	}
	if _, err := FromUint64[int64](uint64(math.MaxInt64) + 1); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("int64 overflow error = %v, want ErrOutOfRange", err)
	}
}

func TestFromInt64ChecksUnsignedTargetBoundary(t *testing.T) {
	for _, test := range []struct {
		value int64
		want  uint64
	}{{value: 0, want: 0}, {value: math.MaxInt64, want: math.MaxInt64}} {
		converted, err := FromInt64[uint64](test.value)
		if err != nil || converted != test.want {
			t.Fatalf("FromInt64(%d) = %d, %v", test.value, converted, err)
		}
	}
	if _, err := FromInt64[uint64](-1); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("negative conversion error = %v, want ErrOutOfRange", err)
	}
}

func assertIntConversion[T int32 | uint16 | uint32 | uint64](t *testing.T, input int, want T) {
	t.Helper()
	got, err := FromInt[T](input)
	if err != nil || got != want {
		t.Fatalf("FromInt(%d) = %v, %v; want %v", input, got, err, want)
	}
}

func assertUint64Conversion[T int32 | int | int64](t *testing.T, input uint64, want T) {
	t.Helper()
	got, err := FromUint64[T](input)
	if err != nil || got != want {
		t.Fatalf("FromUint64(%d) = %v, %v; want %v", input, got, err, want)
	}
}
