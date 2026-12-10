package fastcache

import (
	"bytes"
	"testing"
)

func TestCallerCanReuseBuffers(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  func(*Cache, []byte, []byte)
		get  func(*Cache, []byte, []byte) []byte
		size int
	}{
		{"Set", (*Cache).Set, (*Cache).Get, 32},
		{"SetBig", (*Cache).SetBig, (*Cache).GetBig, 1 << 17},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := New(1 << 20)
			defer c.Reset()

			key, value := []byte("key"), bytes.Repeat([]byte{'a'}, tt.size)
			want := bytes.Clone(value)
			tt.set(c, key, value)
			if string(key) != "key" || !bytes.Equal(value, want) {
				t.Fatal("storing an entry modified the caller's inputs")
			}
			key[0], value[0] = 'K', 'b'

			lookup := []byte("key")
			got := tt.get(c, nil, lookup)
			if !bytes.Equal(got, want) || string(lookup) != "key" {
				t.Fatal("reading after input reuse did not preserve the stored value or lookup key")
			}
			got[0] = 'z'
			lookup[0] = 'K'
			if !bytes.Equal(tt.get(c, nil, []byte("key")), want) {
				t.Fatal("changing the returned bytes modified the cached value")
			}
		})
	}
}
