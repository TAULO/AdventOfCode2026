package main

import (
	"fmt"
)

type instructions struct {
	name      string
	operation func(int) int
}

func main() {
	// fancy microwave
	// [9] [*9] [/2] [1->9] [oct] [bksp]
	// valid [9]
	// [5] [*7] [*6] [1->9] [oct] [bksp] [9] [/2] [0->8]
	// valid 5, 9, 8
	times9 := func(num int) int { return times(num, 9) }
	divide2 := func(num int) int { return divide(num, 2) }
	replace19 := func(num int) int { return replace(num, 9, 1) }

	ops := []instructions{
		{"times9", times9},
		{"divide2", divide2},
		{"replace19", replace19},
		{"octal", octal},
		{"bksp", bksp},
	}

	fmt.Println(ops)

	fmt.Println(octal(173))

	nums := []int{1, 2, 2, 3, 4, 5, 5, 6, 7, 8, 9, 10, 11}
	duplicates := hasDuplicate(nums)

	fmt.Println(duplicates)
}

func times(n1 int, n2 int) int {
	return n1 * n2
}

func divide(n1 int, n2 int) int {
	return int(float64(n1) / float64(n2))
}

func replace(n int, a int, b int) int {
	nums := _digits(n)

	result := 0
	for i := range nums {
		if nums[i] == a {
			nums[i] = b
		}

		result = result*10 + nums[i]
	}

	return result
}

func octal(n int) int {
	result, multiplier := 0, 1

	for n > 0 {
		result += (n % 8) * multiplier
		multiplier *= 10
		n /= 8
	}

	return result
}

func bksp(n int) int {
	nums := _digits(n)

	if len(nums) > 1 {
		nums = nums[:len(nums)-1]

		result := 0
		for _, digit := range nums {
			result = result*10 + digit
		}

		return result
	}

	return 0
}

func _digits(n int) []int {
	if n == 0 {
		return []int{0}
	}

	var result []int

	for n > 0 {
		digit := n % 10
		result = append(result, digit)
		n /= 10
	}

	// Reverse the slice to get the correct order
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return result
}

func _distinct(nums []int) []int {
	newNums := make(map[int]int, len(nums))
	distinctNums := make([]int, 0, len(nums))

	for _, num := range nums {
		if newNums[num] == 0 {
			newNums[num] = 1
			distinctNums = append(distinctNums, num)
		}

		continue
	}

	return distinctNums
}

func _count(nums []int) int {
	result := 0

	for _, num := range nums {
		result += num
	}

	return result
}

func hasDuplicate(nums []int) bool {
	temp := make(map[int]int)
	for i, num := range nums {
		temp[num] = i
	}

	return len(temp) != len(nums)
}

// 00010110
