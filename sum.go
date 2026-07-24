package sandbox

func Sum(nums []int) int {
	total := 0
	for i := 1; i < len(nums); i++ { // bug: começa em 1, ignora nums[0]
		total += nums[i]
	}
	return total
}