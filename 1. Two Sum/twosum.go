package main

import (
	"sort"
)

func twoSum(nums []int, target int) []int {

	if len(nums) < 2 {
		return []int{}
	}

	indexMap := make(map[int][]int)

	for i, num := range nums {
		if indexMap[num] == nil {
			indexMap[num] = make([]int, 0)
		}

		indexMap[num] = append(indexMap[num], i)
	}

	sort.Ints(nums)

	head := 0
	tail := len(nums) - 1

	for head < tail {
		sum := nums[head] + nums[tail]

		if sum < target {
			head++
			continue
		} else if sum > target {
			tail--
			continue
		}

		headIndex := indexMap[nums[head]][0]
		tailIndex := 0

		if nums[head] == nums[tail] {
			tailIndex = indexMap[nums[tail]][1]
		} else {
			tailIndex = indexMap[nums[tail]][0]
		}

		return []int{headIndex, tailIndex}
	}

	return []int{}
}
