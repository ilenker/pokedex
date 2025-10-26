package main

import (
	"fmt"
	"time"
	"testing"
	papi "github.com/ilenker/pokedex/internal/pokeapi"
)

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input string
		expected []string
	} {
		{
			input:  "Hello, World!",
			expected: []string{"hello,", "world!"},
		},
		{
			input:  "     Hello,       World!     ",
			expected: []string{"hello,", "world!"},
		},
		{
			input:  "\n   HELLO  \n    wOrLd!     ",
			expected: []string{"hello", "world!"},
		},
	}

	for _, c := range cases {

		actual := cleanInput(c.input)

		if x, y := len(actual), len(c.expected); x != y {
			t.Errorf("\ninput  len: %d\noutput len: %d\n", x, y)
		}

		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("\nReceived:\t%s\nExpected:\t%s\n", actual[i], c.expected[i])
			}
		}

	}
}


func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte

	}{

		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",

			val: []byte("moretestdata"),
		},
	}


	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := papi.NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := papi.NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
