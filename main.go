package main
import (
	"fmt"
)

func main() {
	var n int

	for {
		fmt.Println("Enter a number: ")
	_, err := fmt.Scanln(&n)

	if err != nil || n <= 0{
		fmt.Println("Please enter a valid positive integer.")
		continue
	}
	break
	}
	fmt.Println(raindrops(n))
}