package main

// bench: category=startup
// Start-up with a standard package: one line printed with fmt, for start-up
// time, executable size, and the compile time of a program that imports the
// standard library.

import "fmt"

func main() {
	fmt.Println("hello", 42, 3.5, []int{1, 2})
}
