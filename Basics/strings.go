package Basics

func Palindrome(str string) bool {
	ispalindrome := true
	for i := 0; i <= len(str)/2; i++ {
		if str[i] != str[len(str)-1-i] {
			ispalindrome = false
			break
		}
	}
	return ispalindrome

}

func ReverseString(Str string) string {
	var newStrig string
	for i := len(Str) - 1; i >= 0; i-- {
		newStrig += string(Str[i])
	}
	return newStrig
}
