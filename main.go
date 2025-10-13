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

	fmt.Println()
	arr := []int{1, 2, 3, 1, 8, 8, 3, 9, 6}
	Basics.FindDuplicate(arr)

	fmt.Println()
	ar := []int{34, 32, 14, 18, 86, 13, 19, 6}
	minV, maxV := Basics.FindMinMax(ar)
	fmt.Printf("  Min  = %d and Max = %d of %v \n ", minV, maxV, ar)

	fmt.Println()
	str := "Hello World"
	vowels, constants := Basics.CountVowelsConstants(str)
	fmt.Printf("  vowels  = %d and constants = %d of %s \n ", vowels, constants, str)

	fmt.Println()
	arS := []int{34, 32, 14, 18, 86, 13, 19, 6}
	x, err := Basics.FindSecondLargestElm(ar)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("  The Second Largerst Element is %d of array %v \n ", x, arS)
	}

}
