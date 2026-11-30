package main

import (
	"fmt"

	"github.com/jpomherr/tempconv/converter"
)

func main() {
	fmt.Println("hello world")
	fmt.Println(converter.ParseUnit(" c    x"))
}
