package solution

func FindMin(numbers *[]int) int {
	if numbers == nil || len(*numbers) == 0 {
		return 0
	}

	min := (*numbers)[0]
	for _, num := range *numbers {
		if num < min {
			min = num
		}
	}
	return min
}
