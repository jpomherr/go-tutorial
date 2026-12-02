package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"

	"github.com/fatih/color"
	"github.com/jpomherr/tempconv/converter"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
func run(args []string, stdout, stderr io.Writer) int {

	// Crea el flagset y define las flags
	fs := flag.NewFlagSet("tempconv", flag.ContinueOnError)
	from := fs.String("from", "C", "input unit")
	to := fs.String("to", "F", "output unit")
	isVerbose := fs.Bool("v", false, "verbose: enable DEBUG logs")

	// Parsea las flags y si se produce algun error lanza un error de uso
	if parseErr := fs.Parse(args); parseErr != nil {
		slog.Error("usage error: bad flag", "error", parseErr)
		fmt.Fprintln(stderr, "usage: tempconv [-from UNIT] [-to UNIT] [-v] VALUE")
		return 2
	}

	// Si se especifica la flag -v entonces se veran los logs de debug
	var level slog.Level

	if *isVerbose {
		level = slog.LevelDebug
	} else {
		level = slog.LevelInfo
	}

	handler := slog.NewTextHandler(stderr, &slog.HandlerOptions{
		Level: level,
	})

	logger := slog.New(handler)
	slog.SetDefault(logger)

	// Si hay mas de un valor o ninguno lanza un error de uso
	restArgs := fs.Args()

	if len(restArgs) != 1 {
		slog.Error("usage error: missing/extra args")
		fmt.Fprintln(stderr, "usage: tempconv [-from UNIT] [-to UNIT] [-v] VALUE")
		return 2
	}

	// Si el valor no es un numero lanza un error de uso
	value, err := strconv.ParseFloat(restArgs[0], 64)

	if err != nil {
		slog.Error("usage error: value not a number", "error", err)
		fmt.Fprintln(stderr, "usage: tempconv [-from UNIT] [-to UNIT] [-v] VALUE")
		return 2
	}

	fromUnit, errFromUnit := converter.ParseUnit(*from)
	toUnit, errToUnit := converter.ParseUnit(*to)

	if errFromUnit != nil {
		slog.Error("invalid unit", "error", errFromUnit.Error())
		fmt.Fprintln(stderr, "usage: tempconv [-from UNIT] [-to UNIT] [-v] VALUE")
		return 2
	}

	if errToUnit != nil {
		slog.Error("invalid unit", "error", errToUnit.Error())
		fmt.Fprintln(stderr, "usage: tempconv [-from UNIT] [-to UNIT] [-v] VALUE")
		return 2
	}

	newvalue, newerr := converter.Convert(value, fromUnit, toUnit)
	slog.Debug("converting", "value", value, "from", *from, "to", *to)

	if newerr != nil && errors.Is(newerr, converter.ErrBelowAbsoluteZero) {
		slog.Error("conversion failed", "error", newerr)
		return 1
	}

	if newerr != nil && errors.Is(newerr, converter.ErrUnknownUnit) {
		slog.Error("usage error: unknown unit", "error", newerr)
		fmt.Fprintln(stderr, "usage: tempconv [-from UNIT] [-to UNIT] [-v] VALUE")
		return 2
	}

	fmt.Println(color.GreenString("%.2f °%v = %.2f °%v", value, fromUnit, newvalue, toUnit))

	return 0
}
