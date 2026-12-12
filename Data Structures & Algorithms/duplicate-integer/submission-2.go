func hasDuplicate(nums []int) bool {
    vis := make(map[int]bool)
	for _, v := range nums {
		if vis[v] {
			return true;
		}
		vis[v] = true
	}
	return false
}
