package main

// EvenOrOdd は number が偶数なら "even"、奇数なら "odd" を返す。
func EvenOrOdd(number int) string {
	if number%2 == 0 {
		return "even"
	} else {
		return "odd"
	}
}
