package converter

import (
	"errors"
	"fmt"
	"strings"
)

// Unit is a temperature unit.
type Unit string

const (
	Celsius    Unit = "C"
	Fahrenheit Unit = "F"
	Kelvin     Unit = "K"
)

// Sentinel errors — compare them with errors.Is.
var (
	ErrUnknownUnit       = errors.New("unknown unit")
	ErrBelowAbsoluteZero = errors.New("temperature below absolute zero")
)

// ConversionError gives context about a failed conversion.
type ConversionError struct {
	Value float64 // the input value
	Unit  Unit    // the input unit
	Err   error   // the underlying cause (e.g. ErrBelowAbsoluteZero)
}

//func (e *ConversionError) Error() string
//func (e *ConversionError) Unwrap() error

func ParseUnit(s string) (Unit, error) {
	switch strings.ToUpper(strings.Trim(s, " ")) {
	case string(Celsius):
		return Celsius, nil
	case string(Fahrenheit):
		return Fahrenheit, nil
	case string(Kelvin):
		return Kelvin, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownUnit, s)
	}
}

//func Convert(value float64, from, to Unit) (float64, error)
