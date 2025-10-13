package main

import (
	Basics "dsa/Basics"
	"testing"
)

func BenchmarkFibonacciRecursive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Basics.FibonacciRecursive(20)
	}
}

func BenchmarkFibonacci(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Basics.Fibonnaci(20)
	}
}
