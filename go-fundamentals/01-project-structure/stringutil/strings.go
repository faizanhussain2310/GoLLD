package stringutil

import "strings"

func Reverse(s string) string {
	var newS strings.Builder
	length := len(s)
	for i := length-1; i>=0; i-- {
		newS.WriteByte(s[i])
	}
	return newS.String()
}

func IsPalindrome(s string) bool {
	length := len(s)
	for i := 0; i<length/2; i++ {
		if(s[i]!=s[length-i-1]) {
			return false
		}
	}
	return true
}