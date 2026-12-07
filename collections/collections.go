package collections

// RotateLeft returns a new slice with the elements moved k places to the left.
// The input slice is not modified.
func RotateLeft(nums []int, k int) []int {
	n := len(nums)
	out := make([]int, n)
	if n == 0 {
		return out
	}

	k = ((k % n) + n) % n
	copy(out, nums[k:])
	copy(out[n-k:], nums[:k])
	return out
}

// Unique returns the strings without duplicates, keeping the first occurrence order.
func Unique(items []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(items))
	for _, s := range items {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
