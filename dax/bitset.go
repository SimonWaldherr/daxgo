package dax

import "math/bits"

// Bitset is a compact set of row indices [0..n).
// It is used to represent filter context efficiently (WASM-friendly).
type Bitset struct {
	words []uint64
	n     int
}

func NewBitset(n int) Bitset {
	if n < 0 {
		n = 0
	}
	return Bitset{words: make([]uint64, (n+63)/64), n: n}
}

func NewBitsetAll(n int) Bitset {
	b := NewBitset(n)
	for i := range b.words {
		b.words[i] = ^uint64(0)
	}
	// mask last word so bits beyond n are 0
	if n == 0 || len(b.words) == 0 {
		return b
	}
	if rem := uint(n % 64); rem != 0 {
		b.words[len(b.words)-1] = (uint64(1) << rem) - 1
	}
	return b
}

func (b Bitset) Len() int { return b.n }

func (b Bitset) Clone() Bitset {
	out := NewBitset(b.n)
	copy(out.words, b.words)
	return out
}

func (b Bitset) Get(i int) bool {
	if i < 0 || i >= b.n {
		return false
	}
	w := i / 64
	o := uint(i % 64)
	return (b.words[w]>>o)&1 == 1
}

func (b *Bitset) Set(i int) {
	if i < 0 || i >= b.n {
		return
	}
	w := i / 64
	o := uint(i % 64)
	b.words[w] |= 1 << o
}

func (b *Bitset) Clear(i int) {
	if i < 0 || i >= b.n {
		return
	}
	w := i / 64
	o := uint(i % 64)
	b.words[w] &^= 1 << o
}

func (b *Bitset) AndWith(other Bitset) {
	if b.n != other.n {
		// conservative: AND only overlapping words
		nw := len(b.words)
		if len(other.words) < nw {
			nw = len(other.words)
		}
		for i := 0; i < nw; i++ {
			b.words[i] &= other.words[i]
		}
		for i := nw; i < len(b.words); i++ {
			b.words[i] = 0
		}
		return
	}
	for i := range b.words {
		b.words[i] &= other.words[i]
	}
}

func (b Bitset) Any() bool {
	for _, w := range b.words {
		if w != 0 {
			return true
		}
	}
	return false
}

func (b Bitset) Count() int {
	c := 0
	for _, w := range b.words {
		c += bits.OnesCount64(w)
	}
	return c
}

// ForEachSet calls fn for each set bit index in ascending order.
// If fn returns false, iteration stops early.
func (b Bitset) ForEachSet(fn func(i int) bool) {
	base := 0
	for _, w := range b.words {
		x := w
		for x != 0 {
			tz := bits.TrailingZeros64(x)
			i := base + tz
			if i >= b.n {
				return
			}
			if !fn(i) {
				return
			}
			x &= x - 1
		}
		base += 64
	}
}
