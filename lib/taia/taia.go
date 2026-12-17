// Package taia implements the TAIA64 time format: TAI64 seconds
// extended with nanosecond and attosecond fields.
package taia

import (
	"encoding/binary"
	"errors"
	"fmt"
	"go-libtai/lib/tai"
	"math"
	"strings"
	"time"
)

// TAIA is a high-precision time: TAI seconds plus nanoseconds
// and attoseconds.
type TAIA struct {
	Sec  tai.TAI // TAI seconds
	Nano uint32  // Nanoseconds (0-999,999,999)
	Atto uint32  // Attoseconds (0-999,999,999)
}

const (
	NanoInSec  = 1_000_000_000
	AttoInNano = 1_000_000_000
)

// Standard error values for TAIA arithmetic.
var ErrOverflow = errors.New("taia: overflow")
var ErrUnderflow = errors.New("taia: underflow")

// TaiaPack is the number of bytes in a packed TAIA64 value.
const TaiaPack = 16

// TaiaFmtFrac is the width of the formatted fractional part.
const TaiaFmtFrac = 19

// Now returns the current time in TAIA format. Nanoseconds come from
// the system clock; attoseconds are zero, as Go does not provide them.
func Now() TAIA {
	now := time.Now()
	return TAIA{
		Sec:  tai.TAI{Sec: tai.TaiUnixOffset + uint64(now.Unix())},
		Nano: uint32(now.Nanosecond()),
		Atto: 0,
	}
}

// Frac returns the fractional part of the TAIA time as a float64.
func (t TAIA) Frac() float64 {
	return (float64(t.Atto)*float64(1e-09) + float64(t.Nano)) * float64(1e-09)
}

// FmtFrac returns the fractional part as an 18-digit string:
// 9 digits of nanoseconds followed by 9 digits of attoseconds.
func (t *TAIA) FmtFrac() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "%09d%09d", t.Nano, t.Atto)
	return builder.String()
}

// Approx returns t as a float64 in seconds, losing precision for
// large values.
func (t TAIA) Approx() float64 {
	return float64(t.Sec.Sec) + t.Frac()
}

// Less returns true if time t is earlier than time u.
func (t TAIA) Less(u TAIA) bool {
	if t.Sec.Sec < u.Sec.Sec {
		return true
	}
	if t.Sec.Sec > u.Sec.Sec {
		return false
	}
	if t.Nano < u.Nano {
		return true
	}
	if t.Nano > u.Nano {
		return false
	}
	return t.Atto < u.Atto
}

// Half returns t divided by two, carrying across the second,
// nanosecond, and attosecond fields.
func (t TAIA) Half() TAIA {
	return TAIA{
		Sec:  tai.TAI{Sec: t.Sec.Sec / 2},
		Nano: uint32((uint64(t.Sec.Sec%2)*1_000_000_000 + uint64(t.Nano)) / 2),
		Atto: uint32((uint64(t.Nano%2)*1_000_000_000 + uint64(t.Atto)) / 2),
	}
}

// Uint sets the second field to s and zeroes the fractional fields.
func (t *TAIA) Uint(s uint) {
	t.Sec.Sec = uint64(s)
	t.Nano = 0
	t.Atto = 0
}

// Tai returns the TAI seconds component of t.
func (t TAIA) Tai() tai.TAI {
	return tai.TAI{Sec: t.Sec.Sec}
}

// String returns a string representation of the TAIA value.
func (t TAIA) String() string {
	return fmt.Sprintf("%18d%.12f", t.Sec.Sec, t.Frac())
}

// Pack returns the 16-byte big-endian TAIA64 encoding of t:
// 8 bytes seconds, 4 bytes nanoseconds, 4 bytes attoseconds.
func (t TAIA) Pack() [TaiaPack]byte {
	var s [TaiaPack]byte
	binary.BigEndian.PutUint64(s[:8], t.Sec.Sec)
	binary.BigEndian.PutUint32(s[8:], t.Nano)
	binary.BigEndian.PutUint32(s[12:], t.Atto)
	return s
}

// Unpack decodes a 16-byte big-endian TAIA64 value.
func Unpack(s [TaiaPack]byte) TAIA {
	return TAIA{
		Sec:  tai.TAI{Sec: binary.BigEndian.Uint64(s[:8])},
		Nano: binary.BigEndian.Uint32(s[8:]),
		Atto: binary.BigEndian.Uint32(s[12:]),
	}
}

// Add returns u+v, carrying overflow from attoseconds to nanoseconds
// to seconds. It returns ErrOverflow if the sum exceeds 64 bits.
func (u TAIA) Add(v TAIA) (TAIA, error) {
	newSec := uint64(0)
	newNano := u.Nano + v.Nano
	newAtto := u.Atto + v.Atto

	if newAtto >= 1_000_000_000 {
		newAtto -= 1_000_000_000
		newNano++
	}

	if newNano >= 1_000_000_000 {
		newNano -= 1_000_000_000
		newSec++
	}

	if u.Sec.Sec > math.MaxUint64-v.Sec.Sec {
		return TAIA{}, ErrOverflow
	}
	resSec := u.Sec.Sec + v.Sec.Sec
	if resSec > math.MaxUint64-newSec {
		return TAIA{}, ErrOverflow
	}

	return TAIA{
		Sec:  tai.TAI{Sec: resSec + newSec},
		Nano: newNano,
		Atto: newAtto,
	}, nil
}

// Sub returns u-v, borrowing across fields as needed.
// It returns ErrUnderflow if v is later than u.
func (u TAIA) Sub(v TAIA) (TAIA, error) {
	newSec := u.Sec.Sec
	newNano := u.Nano
	newAtto := u.Atto

	if newAtto < v.Atto {
		if newNano == 0 {
			if newSec == 0 {
				return TAIA{}, ErrUnderflow
			}
			newSec--
			newNano = 999_999_999
		} else {
			newNano--
		}
		newAtto += 1_000_000_000
	}
	newAtto -= v.Atto

	if newNano < v.Nano {
		if newSec == 0 {
			return TAIA{}, ErrUnderflow
		}
		newSec--
		newNano += 1_000_000_000
	}
	newNano -= v.Nano

	if newSec < v.Sec.Sec {
		return TAIA{}, ErrUnderflow
	}
	newSec -= v.Sec.Sec

	return TAIA{
		Sec:  tai.TAI{Sec: newSec},
		Nano: newNano,
		Atto: newAtto,
	}, nil
}
