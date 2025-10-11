package main

func longestPalindrome(s string) string {
	if len(s) < 2 {
		return s
	}

	start, maxLen := 0, 1

	for i := 0; i < len(s); {
		if len(s)-i <= maxLen/2 {
			break
		}

		left, right := i, i
		for right < len(s)-1 && s[right] == s[right+1] {
			right++
		}

		i = right + 1
		for right < len(s)-1 && left > 0 && s[right+1] == s[left-1] {
			right++
			left--
		}

		if newLen := right - left + 1; newLen > maxLen {
			start = left
			maxLen = newLen
		}
	}

	return s[start : start+maxLen]

}

func main() {
	res := longestPalindrome("babad")

	println(res)
}
