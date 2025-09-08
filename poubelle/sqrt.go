package piscine

func Sqrt(n int) int {
	if n < 0 {
		return 0
	}
	if n == 0 || n == 1 {
		return n
	}

	var left, right, mid int = 1, n, 0

	for left <= right {
		mid = (left + right) / 2
		if mid*mid == n {
			return mid
		} else if mid*mid < n {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return 0
}
