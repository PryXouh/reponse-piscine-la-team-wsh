package student

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	result := 1
	for i := 1; i <= nb; i++ {
		result = result * i
		if result < i {
			return 0
		}
	}
	return result
}
