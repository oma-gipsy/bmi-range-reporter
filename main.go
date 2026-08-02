package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "bmi:", err)
		os.Exit(2)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("bmi", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	kg := fs.Float64("kg", 0, "body mass in kilograms")
	cm := fs.Float64("cm", 0, "height in centimetres")
	lb := fs.Float64("lb", 0, "body mass in pounds")
	inches := fs.Float64("in", 0, "height in inches")
	asJSON := fs.Bool("json", false, "emit a JSON object")

	if err := fs.Parse(args); err != nil {
		return err
	}

	metric := *kg != 0 || *cm != 0
	imperial := *lb != 0 || *inches != 0
	if metric == imperial {
		return errors.New("use either metric flags (--kg, --cm) or imperial flags (--lb, --in)")
	}

	system := "imperial"
	if metric {
		system = "metric"
	}

	report, err := Compute(Input{
		System:      system,
		Kilograms:   *kg,
		Centimeters: *cm,
		Pounds:      *lb,
		Inches:      *inches,
	})
	if err != nil {
		return err
	}

	if *asJSON {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	}

	fmt.Fprintf(out, "BMI: %.2f\nCategory: %s\n", report.BMI, report.Category)
	return nil
}
