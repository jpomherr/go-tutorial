package main

import (
	"flag"
	"fmt"
	"strconv"

	"github.com/jpomherr/tempconv/converter"
)

func main() {
	from := flag.String("from", "C", "input unit")
	to := flag.String("to", "F", "output unit")
	isVerbose := flag.Bool("verbose", false, "verbose: enable DEBUG logs")

	flag.Parse()

	args := flag.Args()

	if len(args) < 1 {
		fmt.Println("usage error: missing/extra args, value not a number, unknown unit, bad flag")
		return
	}

	value, err := strconv.ParseFloat(args[0], 64)

	if err != nil {
		fmt.Println("usage error: missing/extra args, value not a number, unknown unit, bad flag")
		return
	}

	fmt.Println(isVerbose, args)
	fmt.Println(converter.Convert(value, converter.Unit(*from), converter.Unit(*to)))
}
