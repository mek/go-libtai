// Package tai implements the TAI64 time format: a linear time scale
// without leap seconds.
package tai

import (
	"encoding/binary"
	"errors"
	"math"
	"time"
)

// Standard error values for TAI arithmetic.
var ErrOverflow = errors.New("tai: overflow")
var ErrUnderflow = errors.New("tai: underflow")

// TaiPack is the number of bytes in a packed TAI64 value.
const TaiPack = 8

// TAI is a moment in International Atomic Time, stored as seconds
// since the TAI epoch in a 64-bit unsigned integer.
type TAI struct {
	Sec uint64
}

// TaiUnixOffset converts Unix time to TAI: the TAI value at
// 1970-01-01 00:00:00 UTC, which is 2^62 + 10 seconds after the TAI epoch.
const TaiUnixOffset uint64 = 4611686018427387914

// Now returns the current TAI time from the system clock,
// assuming the clock is synchronized to UTC.
func Now() TAI {
	return TAI{Sec: TaiUnixOffset + uint64(time.Now().Unix())}
}

// Approx returns t as a float64, losing precision for large values.
func (t TAI) Approx() float64 {
	return float64(t.Sec)
}

// Less returns true if time t is earlier than time u.
func (t TAI) Less(u TAI) bool {
	return t.Sec < u.Sec
}

// Pack returns the 8-byte big-endian TAI64 encoding of t.
func (t TAI) Pack() [TaiPack]byte {
	var s [TaiPack]byte
	binary.BigEndian.PutUint64(s[:], t.Sec)
	return s
}

// Unpack decodes an 8-byte big-endian TAI64 value.
func Unpack(s [TaiPack]byte) TAI {
	return TAI{Sec: binary.BigEndian.Uint64(s[:])}
}

// Add returns u+v. It returns ErrOverflow if the sum exceeds 64 bits.
func (u TAI) Add(v TAI) (TAI, error) {
	if u.Sec > math.MaxUint64-v.Sec {
		return TAI{}, ErrOverflow
	}
	return TAI{Sec: u.Sec + v.Sec}, nil
}

// Sub returns u-v. It returns ErrUnderflow if v is later than u.
func (u TAI) Sub(v TAI) (TAI, error) {
	if u.Sec < v.Sec {
		return TAI{}, ErrUnderflow
	}
	return TAI{Sec: u.Sec - v.Sec}, nil
}

// HexDigit returns the lowercase hex character for n in [0, 15],
// or '0' for any other value.
func HexDigit(n byte) byte {
	if n < 10 {
		return '0' + n
	}
	if n < 16 {
		return 'a' + (n - 10)
	}
	return '0'
}
