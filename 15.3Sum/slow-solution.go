package main

import (
	"sort"
)

func threeSum(nums []int) [][]int {

	i := 0
	triplets := [][]int{}

	if len(nums) < 3 {
		return triplets
	}

	sort.Ints(nums)

	//fix one number, and find two sum in the rest of the array
	for i < len(nums) {

		if nums[i] > 0 {
			return triplets
		}

		if i > 0 && nums[i] == nums[i-1] {
			i++
			continue
		}

		tuple := twoSum(nums[i+1:], -nums[i])

		if len(tuple) > 0 {

			for t := 0; t < len(tuple); t++ {
				tp := tuple[t]
				triplets = append(triplets, []int{nums[i], tp[0], tp[1]})

			}
		}

		i++
	}

	return triplets
}

func twoSum(nums []int, target int) [][]int {
	head := 0
	tail := len(nums) - 1

	res := [][]int{}

	for head < tail {

		sum := nums[head] + nums[tail]

		if sum < target {
			head++
			continue
		} else if sum > target {
			tail--
			continue
		}

		res = append(res, []int{nums[head], nums[tail]})

		//skip equal heads and tails
		for head < tail && nums[head] == nums[head+1] {
			head++
		}

		for head < tail && nums[tail] == nums[tail-1] {
			tail--
		}

		head++
		tail--
	}

	return res
}
