package main

import (
	"fmt"
	"stringParser/unpacker"
)

func main() {
	data := "a2b\\34"
	fmt.Println(unpacker.Unpack(data))
}
