package utils

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/unicode"
)

func FNV1_32(s string) uint32 {
	hash := uint32(2166136261)
	for _, c := range s {
		hash *= 16777619
		hash ^= uint32(c)
	}
	return hash
}

func FiletimeToTime(low, high uint32) time.Time {
	nsec := int64(high)<<32 + int64(low)
	nsec *= 100
	days := 369*365 + 89
	secs := int64(days) * 24 * 60 * 60
	offset := secs * int64(time.Second)
	unixNsec := nsec - offset
	return time.Unix(0, unixNsec)
}

func TimeToFiletime(t uint64) (low, high uint32) {
	days := 369*365 + 89
	secs := uint64(days) * 24 * 60 * 60
	offset := secs * uint64(time.Second)
	nsec := t + offset
	return uint32(nsec / 100), uint32(nsec / 100 >> 32)
}

func UTF16toUTF8(data []byte) (string, error) {
	utf8Data, err := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder().Bytes(data)
	if err != nil {
		return "", fmt.Errorf("failed to decode UTF-16 data: %w", err)
	}
	return string(utf8Data), nil
}

func UTF32toUTF8(data []byte) (string, error) {
	if len(data)%4 != 0 {
		return "", fmt.Errorf("data length must be a multiple of 4")
	}

	// return an empty string if the input is empty
	if len(data) == 0 {
		return "", nil
	}

	// Slice for UTF-8 output
	var utf8Out []byte

	// Iterate over the input data 4 bytes at a time
	for i := 0; i < len(data); i += 4 {
		// Convert 4 bytes to a uint32 (assuming little-endian order)
		runeValue := binary.LittleEndian.Uint32(data[i : i+4])

		// Ensure runeValue is a valid Unicode code point
		if runeValue > utf8.MaxRune {
			return "", fmt.Errorf("invalid Unicode code point U+%X", runeValue)
		}

		// Prepare a buffer to hold the UTF-8 encoding of the rune
		buf := make([]byte, 4) // Maximum UTF-8 length for a single rune
		n := utf8.EncodeRune(buf, rune(runeValue))

		// Append the encoded UTF-8 bytes to the output slice
		utf8Out = append(utf8Out, buf[:n]...)
	}

	return string(utf8Out), nil
}

func UTF8toUTF16(s string) ([]byte, error) {
	utf16Data, err := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewEncoder().Bytes([]byte(s))
	if err != nil {
		return nil, fmt.Errorf("failed to encode UTF-8 data: %w", err)
	}

	return utf16Data, nil
}

func UTF8toUTF32(s string) []byte {
	// return an empty slice if the input is empty
	if len(s) == 0 {
		return nil
	}

	// Slice for UTF-32 output
	var utf32Out []byte

	// Iterate over the input string
	for _, r := range s {
		// Ensure r is a valid Unicode code point
		if r > utf8.MaxRune {
			continue
		}

		// Prepare a buffer to hold the UTF-32 encoding of the rune
		buf := make([]byte, 4) // UTF-32 is 4 bytes
		binary.LittleEndian.PutUint32(buf, uint32(r))

		// Append the encoded UTF-32 bytes to the output slice
		utf32Out = append(utf32Out, buf...)
	}

	return utf32Out
}

func MinBytes(n int) int {
	if n == 0 {
		return 1 // to represent 0 at least one byte is needed
	}
	// bits.Len returns the minimum number of bits required to represent the integer
	return (bits.Len(uint(n)) + 7) / 8
}
