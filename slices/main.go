package main

import "fmt"

func main() {
	array := [5]string{
		"a",
		"b",
	}

	slice := array[1:3]
	slice[1] = "cd"

	slice = append(slice, "ab")

	for index, str := range array {
		fmt.Printf("array %d: %s\n", index, str)
	}
}
