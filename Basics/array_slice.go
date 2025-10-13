package Basics

import (
	"fmt"
	"sort"
)

func Sum(a []int) int {
	total := 0
	for _, v := range a {
		total += v
	}
	return total
}

func ReverseArr(a []int) []int {

	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
	return a
}

func FindDuplicate(arr []int) {
	freq := make(map[int]int)

	for _, v := range arr {
		freq[v]++
	}

	for k, v := range freq {
		if v > 1 {
			fmt.Println("Duplicate:", k)
		}
	}

}

func FindMinMax(arr []int) (int, int) {
	if len(arr) == 0 {
		return 0, 0
	}

	min, max := arr[0], arr[0]
	for _, v := range arr {
		if v > max {
			max = v
		}
		if v < min || min == 0 {
			min = v
		}

	}

	return min, max
}

func FindSecondLargestElm(arr []int) (int, error) {
	if len(arr) < 1 {
		return 0, fmt.Errorf("Only one element in array %v", arr)
	}
	sort.Ints(arr)
	return int(arr[1]), nil
}
