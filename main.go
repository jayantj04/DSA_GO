package main

import (
	"dsa/Basics"
	basics "dsa/Basics"
	"fmt"
)

func main() {

	for i := 0; i < 10; i++ {
		fmt.Printf(" %d ", basics.Fibonnaci(i))
	}
	fmt.Println("")
	fmt.Println("recurisve")

	for i := 0; i < 10; i++ {
		fmt.Printf(" %d ", basics.FibonacciRecursive(i))
	}
	fmt.Println("Arrays")
	a := []int{1, 2, 3, 4, 5}
	b := make([]int, len(a))
	sum := basics.Sum(a)
	copy(b, a)
	fmt.Println()
	fmt.Printf("  sum of %v is %d\n", a, sum)
	revArr := basics.ReverseArr(b)
	fmt.Println()
	fmt.Printf(" Reverse of %v is %d\n", a, revArr)

	fmt.Println()
	fact := Basics.Factorial(8)
	fmt.Printf(" Factorial  of %d is %d\n", 10, fact)

	fmt.Println()
	fmt.Println("Strings")
	palindrome := Basics.Palindrome("123432")
	fmt.Printf("is %s a palindrome := %v  \n", "123432", palindrome)

	fmt.Println()
	ReverString := Basics.ReverseString("a124fg7")
	fmt.Printf("ReverseString of  %s is  %s  \n", "a124fg7", ReverString)

}
