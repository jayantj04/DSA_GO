package Basics

import "slices"

func Sum(a []int) int {
	total := 0
	for _, v := range a {
		total += v
	}
	return total
}

func ReverseArr(a []int) []int {

	slices.Reverse(a)
	return a
}
