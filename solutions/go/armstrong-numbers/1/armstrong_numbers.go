package armstrongnumbers

import "math"

func IsNumber(n int) bool {
	// Set the values for the algorithm to run
	temp := n
	nDigits := 0
	sum := 0

	// Check if n is equal to 0, which is always an Armstrong number
	if n == 0 { return true }

	// Loop throughout the whole number to count how many digits it contains
	for temp > 0 {
		temp /= 10
		nDigits += 1
	}

	// Reset temp, just in case we messed it up
	temp = n

	// Loop and sum to have the final value
	for i := 0; i < nDigits; i++ {
		digit := temp % 10
		temp /= 10
		sum += int(math.Pow(float64(digit), float64(nDigits)))
	}

	// Check if it an Armstrong number
	if sum == n { return true }
	return false
}
