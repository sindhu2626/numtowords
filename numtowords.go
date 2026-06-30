package numtowords

import "fmt"

// MaxNum is the largest number that can be converted to words.
const MaxNum = 999

const MinNum = -999

// Convert converts a number to its English words representation.
func Convert(number int) (string, error) {
	if number < MinNum || number > MaxNum {
		return "", fmt.Errorf("number out of range, must be between %d and %d", MinNum, MaxNum)
	}
	if number == 0 {
		return "zero", nil
	}
	prefix := ""
	if number < 0 {
		prefix = "minus "
	}
	units := [20]string{
		"zero",
		"one",
		"two",
		"three",
		"four",
		"five",
		"six",
		"seven",
		"eight",
		"nine",
		"ten",
		"eleven",
		"twelve",
		"thirteen",
		"fourteen",
		"fifteen",
		"sixteen",
		"seventeen",
		"eighteen",
		"nineteen",
	}
	tens := [8]string{
		"twenty",
		"thirty",
		"forty",
		"fifty",
		"sixty",
		"seventy",
		"eighty",
		"ninety",
	}
	result := ""
	n := Abs(number)
	//or can use number = int(math.Abs(float64(number)))

	if n > 99 {
		hundredsPlace := n / 100
		result += units[hundredsPlace] + " hundred"
		n = n % 100
		if n == 0 {
			return prefix + result, nil
		}
		if n > 0 {
			result += " and "
		}
	}
	if n > 19 {
		tensPlace := n/10 - 2
		result = result + tens[tensPlace]
		n = n % 10
		if n == 0 {
			return prefix + result, nil
		}
		result += " "
	}
	result += units[n]
	return prefix + result, nil
}

func Abs(number int) int {
	if number < 0 {
		return -number
	}
	return number
}
