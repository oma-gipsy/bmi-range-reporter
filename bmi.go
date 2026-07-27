package main

import (
	"errors"
	"fmt"
	"math"
)

// Input describes one measurement in either metric or imperial units.
type Input struct {
	System      string
	Kilograms   float64
	Centimeters float64
	Pounds      float64
	Inches      float64
}

// Report is the machine-readable result emitted by the CLI.
type Report struct {
	BMI      float64 `json:"bmi"`
	Category string  `json:"category"`
	System   string  `json:"system"`
}

// Compute validates the selected unit system and returns a rounded BMI report.
func Compute(in Input) (Report, error) {
	var bmi float64
	switch in.System {
	case "metric":
		if err := requirePositive("weight in kilograms", in.Kilograms); err != nil {
			return Report{}, err
		}
		if err := requirePositive("height in centimetres", in.Centimeters); err != nil {
			return Report{}, err
		}
		metres := in.Centimeters / 100
		bmi = in.Kilograms / (metres * metres)
	case "imperial":
		if err := requirePositive("weight in pounds", in.Pounds); err != nil {
			return Report{}, err
		}
		if err := requirePositive("height in inches", in.Inches); err != nil {
			return Report{}, err
		}
		bmi = 703 * in.Pounds / (in.Inches * in.Inches)
	default:
		return Report{}, errors.New("system must be metric or imperial")
	}

	return Report{
		BMI:      round2(bmi),
		Category: category(bmi),
		System:   in.System,
	}, nil
}

func requirePositive(label string, value float64) error {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("%s must be a positive finite number", label)
	}
	return nil
}

func category(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "Underweight"
	case bmi < 25:
		return "Normal"
	case bmi < 30:
		return "Overweight"
	default:
		return "Obese"
	}
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
