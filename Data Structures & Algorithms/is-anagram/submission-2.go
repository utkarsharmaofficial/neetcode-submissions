import "slices"

func sortString(s string) string {
	t := []rune(s)
	slices.Sort(t)
	fmt.Println(string(t))
	return string(t)
}

func isAnagram(s string, t string) bool {
	return sortString(s) == sortString(t)
}
