package main

import (
	"math"
	"testing"
)

func TestCompute(t *testing.T) {
	tests := []struct {
		name    string
		in      Input
		want    Report
		wantErr bool
	}{
		{name: "metric normal", in: Input{System: "metric", Kilograms: 70, Centimeters: 175}, want: Report{BMI: 22.86, Category: "Normal", System: "metric"}},
		{name: "metric underweight", in: Input{System: "metric", Kilograms: 50, Centimeters: 180}, want: Report{BMI: 15.43, Category: "Underweight", System: "metric"}},
		{name: "metric overweight", in: Input{System: "metric", Kilograms: 85, Centimeters: 175}, want: Report{BMI: 27.76, Category: "Overweight", System: "metric"}},
		{name: "metric obese", in: Input{System: "metric", Kilograms: 100, Centimeters: 170}, want: Report{BMI: 34.6, Category: "Obese", System: "metric"}},
		{name: "imperial normal", in: Input{System: "imperial", Pounds: 154, Inches: 69}, want: Report{BMI: 22.74, Category: "Normal", System: "imperial"}},
		{name: "missing weight", in: Input{System: "metric", Centimeters: 175}, wantErr: true},
		{name: "bad system", in: Input{System: "stone"}, wantErr: true},
		{name: "nan weight", in: Input{System: "metric", Kilograms: math.NaN(), Centimeters: 175}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Compute(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCategoryBoundaries(t *testing.T) {
	tests := []struct {
		bmi  float64
		want string
	}{
		{18.49, "Underweight"},
		{18.5, "Normal"},
		{24.99, "Normal"},
		{25, "Overweight"},
		{29.99, "Overweight"},
		{30, "Obese"},
	}
	for _, tt := range tests {
		if got := category(tt.bmi); got != tt.want {
			t.Errorf("category(%v) = %q, want %q", tt.bmi, got, tt.want)
		}
	}
}
