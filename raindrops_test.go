package main
import "testing"

func TestRainDrops(t *testing.T){
	test := []struct{
		input int
		expected string
	}{
		{1, "1"},
		{3, "Pling"},
		{5, "Plang"},
		{7, "Plong"},
		{15, "PlingPlang"},
		{21, "PlingPlong"},
		{35, "PlangPlong"},
		{105, "PlingPlangPlong"},
	}

	for _, tests := range test{
		results := raindrops(tests.input)
		if results != tests.expected{
			t.Errorf("input %d: expected %s, got %s", tests.input, tests.expected, results)
		}
	}
}