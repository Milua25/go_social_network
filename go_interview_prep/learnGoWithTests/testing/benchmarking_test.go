package testing

import "testing"

func add(a, b int) int {
	return a + b
}

func BenchmarkAdd(b *testing.B) {
	for range b.N {
		add(1, 2)
	}
}
