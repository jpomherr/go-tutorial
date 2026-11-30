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

func (e *ConversionError) Error() string {
	return fmt.Sprintf("cannot convert %g %s: %v", e.Value, e.Unit, e.Err)
}
func (e *ConversionError) Unwrap() error {
	return e.Err
}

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

func Convert(value float64, from, to Unit) (float64, error) {
	fromUnit, fromError := ParseUnit(string(from))
	toUnit, toError := ParseUnit(string(to))

	if fromError != nil {
		return 0, fmt.Errorf("%w: %q", ErrUnknownUnit, from)
	}

	if toError != nil {
		return 0, fmt.Errorf("%w: %q", ErrUnknownUnit, to)
	}

	if fromUnit == Celsius && value < -273.15 {
		return 0, &ConversionError{value, fromUnit, ErrBelowAbsoluteZero}
	}
	if fromUnit == Fahrenheit && value < -459.67 {
		return 0, &ConversionError{value, fromUnit, ErrBelowAbsoluteZero}
	}
	if fromUnit == Kelvin && value < 0 {
		return 0, &ConversionError{value, fromUnit, ErrBelowAbsoluteZero}
	}

	if fromUnit == toUnit {
		return value, nil
	}

	c := 0.0
	if fromUnit == Celsius {
		c = value
	} else if fromUnit == Kelvin {
		c = value - 273.15
	} else {
		c = (value - 32) * 5 / 9
	}

	if toUnit == Celsius {
		return c, nil
	} else if toUnit == Kelvin {
		return c + 273.15, nil
	} else {
		return c*9/5 + 32, nil
	}
}
