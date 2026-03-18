package main

import (
	"fmt"

)

func ReturnValue() any {
	return 1
}

func main() {
	switch val := ReturnValue().(type) {
	case string:
		fmt.Println("string", val)
	case int:
		fmt.Println("integer", val)
	}
}