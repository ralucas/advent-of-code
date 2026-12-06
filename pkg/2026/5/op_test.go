package day5

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOctal(t *testing.T) {
	tests := []struct {
		name   string
		input  int
		expect int
	}{
		{
			name:   "zero",
			input:  0,
			expect: 0,
		},
		{
			name:   "single digit",
			input:  1,
			expect: 1,
		},
		{
			name:   "max single digit",
			input:  7,
			expect: 7,
		},
		{
			name:   "first carry",
			input:  8,
			expect: 10,
		},
		{
			name:   "post-carry",
			input:  9,
			expect: 11,
		},
		{
			name:   "two-digit max",
			input:  63,
			expect: 77,
		},
		{
			name:   "second carry",
			input:  64,
			expect: 100,
		},
		{
			name:   "zero middle digit",
			input:  65,
			expect: 101,
		},
		{
			name:   "byte max",
			input:  255,
			expect: 377,
		},
		{
			name:   "three-digit max",
			input:  511,
			expect: 777,
		},
		{
			name:   "third carry",
			input:  512,
			expect: 1000,
		},
		{
			name:   "arbitrary multi-digit",
			input:  1000,
			expect: 1750,
		},
		{
			name:   "large power of 8",
			input:  4096,
			expect: 10000,
		},
		{
			name:   "32-bit signed max",
			input:  2147483647,
			expect: 17777777777,
		},
	}

	o := &octal{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, o.Do(tt.input))
		})
	}
}

func TestReplacer(t *testing.T) {
	tests := []struct {
		name   string
		input  int
		expect int
	}{
		{
			name:   "two",
			input:  101,
			expect: 909,
		},
		{
			name:   "four",
			input:  111199,
			expect: 999999,
		},
		{
			name:   "single",
			input:  7010,
			expect: 7090,
		},
		{
			name:   "nothing",
			input:  70234567890,
			expect: 70234567890,
		},
	}

	r := &replacer{from: 1, to: 9}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, r.Do(tt.input))
		})
	}
}
