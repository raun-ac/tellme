package main

import (
	"fmt"
	"os"
	
)


func main() {


	if (len(os.Args) < 2) {
		fmt.Println("Usage : tellme <file_name>")
		return
	}

	filename := os.Args[1]


	info, err := os.Stat(filename)

	if (err != nil) {
		fmt.Println("Error")
		return
	}

	fmt.Println("Size (in bytes) : ", info.Size())
}