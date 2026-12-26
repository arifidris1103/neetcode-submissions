func threeSum(nums []int) [][]int {
	var res [][]int
	slices.Sort(nums)

	for i := 0; i < len(nums)-2; i++ {
		// Early exit: if the smallest number is > 0, no three numbers
		// can sum to 0
		if nums[i] > 0 {
			break
		}

		// Skip duplicate values for the first element
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}

		left, right := i+1, len(nums)-1
		for left < right {
			sum := nums[i] + nums[left] + nums[right]

			if sum == 0 {
				res = append(res, []int{nums[i], nums[left], nums[right]})
				left++
				right--

				// Skip duplicate values for the second and third elements
				for left < right && nums[left] == nums[left-1] {
					left++
				}
				for left < right && nums[right] == nums[right+1] {
					right--
				}
			} else if sum < 0 {
				left++
			} else {
				right--
			}
		}
	}
	return res
}

