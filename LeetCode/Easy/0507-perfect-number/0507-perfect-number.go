func checkPerfectNumber(num int) bool {
	if num <= 1 {
		return false
	}

	sum := 1 // 1은 1보다 큰 수의 항상 진약수
	for i := 2; i*i <= num; i++ {
		if num%i == 0 {
			sum += i
			pair := num / i
			if pair != i {
				sum += pair
			}
		}
	}

	return sum == num
}