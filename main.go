package main

import "fmt"

func fizzBuzz(Number int) {
	switch {
	case Number%3 == 0:
		fmt.Println("Fizz")
	case Number%5 == 0:
		fmt.Println("Buzz")
	case Number%15 == 0:
		fmt.Println("FizzBuzz")
	default:
		fmt.Println(Number)
	}
}

func main() {

	for i := 0; i <= 100; i++ {
		fizzBuzz(i)
	}

}
