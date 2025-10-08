package main

import "fmt"

func fibonnaci(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}

	return b
}

func fibonnaciRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return fibonnaciRecursive(n-1) + fibonnaciRecursive(n-2)
}

func main() {

	for i := 0; i < 10; i++ {
		fmt.Printf(" %d ", fibonnaci(i))
	}
	fmt.Println("")
	fmt.Println("recurisve")

	for i := 0; i < 10; i++ {
		fmt.Printf(" %d ", fibonnaciRecursive(i))
	}

}
