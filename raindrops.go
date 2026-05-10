package main
import (
	"fmt"
)

func raindrops(n int)string{
	type rule struct{
		divisor int
		expected string
	}
	rules := []rule{
		{3, "Pling"}, {5, "Plang"}, {7, "Plong"},
	}
	result := ""
	for _, r := range rules{
		if n%r.divisor == 0{
			result += r.expected
		}
	}
	if result == "" {
		return fmt.Sprintf("%d", n)
	}
	return result
}