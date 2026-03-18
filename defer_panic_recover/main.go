package main

import "fmt"

func MakePanic(isPanic bool) {
	if isPanic == true {
		panic("Panic in MakePanic(), Quitting application")
	}
}

func EndApp() {
	if panicMessage := recover(); panicMessage != nil {
		fmt.Printf("Application panic: %s\n", panicMessage)
	}
	fmt.Println("Closing application")
}

func main() {
	defer EndApp()
	fmt.Println("Application started")
	MakePanic(true)
	fmt.Println("Application is running...")
}
