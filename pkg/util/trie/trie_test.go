package trie_test

import (
	"fmt"
	"testing"

	"github.com/ralucas/advent-of-code/pkg/util/trie"
	"github.com/stretchr/testify/assert"
)

func TestTrieExists(t *testing.T) {
	testStr := "hamburger"

	tests := []struct {
		input  string
		expect bool
	}{{
		input:  "ham",
		expect: true,
	}, {
		input:  "hamburger",
		expect: true,
	}, {
		input:  "hamburg",
		expect: true,
	}, {
		input:  "chicken",
		expect: false,
	}, {
		input:  "hamberger",
		expect: false,
	}}

	tr := trie.New(testStr, 20)

	for _, tt := range tests {
		t.Run(fmt.Sprintf("testing [%s]", tt.input), func(t *testing.T) {
			assert.Equal(t, tt.expect, tr.Exists(tt.input))
		})
	}
}

func TestTrieAdd(t *testing.T) {
	testStr := "hamburger"

	tests := []struct {
		input  string
		add    string
		expect bool
	}{{
		input:  "ham",
		add:    "",
		expect: true,
	}, {
		input:  "hamburger",
		add:    "",
		expect: true,
	}, {
		input:  "hamburg",
		add:    "",
		expect: true,
	}, {
		input:  "chicken",
		add:    "chicken",
		expect: true,
	}, {
		input:  "hamberger",
		add:    "",
		expect: false,
	}}

	tr := trie.New(testStr, 20)

	for _, tt := range tests {
		t.Run(fmt.Sprintf("testing [%s]", tt.input), func(t *testing.T) {
			tr.Add(tt.add)
			assert.Equal(t, tt.expect, tr.Exists(tt.input))
		})
	}
}

func TestStringsMinSize(t *testing.T) {
	testStr := "hamburger"

	tr := trie.New(testStr, 20)

	result := tr.StringsMinSize(4)
	assert.Len(t, result, 6)
}

func TestAppend(t *testing.T) {
	testStr := "hamburger"

	tr := trie.New(testStr, 20)
	tr.Add("chicken")

	tr.Append('s')

	assert.True(t, tr.Exists("chickens"))
	assert.True(t, tr.Exists("hamburgers"))
}
