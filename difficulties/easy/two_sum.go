package easy

import (
	"fmt"
)

// My Raw Approach
func TwoSum(nums []int, target int) []int {
	var x []int
	for i := 0; i < len(nums)-1; i++ {
		for j := 1; j < len(nums); j++ {
			if i != j {
				if (nums[i] + nums[j]) == target {
					x = append(x, i, j)
				}
			}
		}
	}
	return x[:2]
}

func RunTwoSum() {
	case_one := []int{2, 7, 11, 15}
	case_two := []int{3, 2, 4}
	case_three := []int{3, 3}
	case_four := []int{2, 5, 5, 11}

	fmt.Println(TwoSum(case_one, 9))
	fmt.Println(TwoSum(case_two, 6))
	fmt.Println(TwoSum(case_three, 6))
	fmt.Println(TwoSum(case_four, 10))
}
