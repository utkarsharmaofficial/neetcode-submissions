func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		prevInd, ok := seen[target - nums[i]]
		if ok {
			return []int{prevInd, i}
		}
		seen[nums[i]] = i
	}
	return nil
}
