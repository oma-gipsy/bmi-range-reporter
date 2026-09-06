# bmi-range-reporter

BMI range reporter for quick metric or imperial checks. The CLI validates one unit system at a time, rounds the index to two decimals, and maps it to a standard category.

## Quick start

```sh
git clone https://github.com/oma-gipsy/bmi-range-reporter.git
cd bmi-range-reporter
go run . --kg 70 --cm 175
```

Output:

```text
BMI: 22.86
Category: Normal
```

## Flags

| Flag | Type | Description |
| --- | --- | --- |
| `--kg` | float | Body mass in kilograms. Metric input. |
| `--cm` | float | Height in centimetres. Metric input. |
| `--lb` | float | Body mass in pounds. Imperial input. |
| `--in` | float | Height in inches. Imperial input. |
| `--json` | bool | Emit a JSON object instead of text. |

Metric mode requires positive `--kg` and `--cm`; imperial mode requires positive `--lb` and `--in`. Do not mix the two systems in one invocation.

## JSON output

```sh
go run . --kg 70 --cm 175 --json
```

```json
{
  "bmi": 22.86,
  "category": "Normal",
  "system": "metric"
}
```

The schema is intentionally small: `bmi` is a rounded number, `category` is one of `Underweight`, `Normal`, `Overweight`, or `Obese`, and `system` is `metric` or `imperial`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Report generated. |
| `2` | Invalid flags, missing values, mixed units, or non-positive measurements. |

## Calculation notes

Metric BMI is `kg / m^2`. Imperial BMI is `703 * lb / in^2`. Category thresholds are applied to the unrounded value, while the displayed and JSON BMI is rounded to two decimal places.

## Tests

```sh
go test ./...
```

Table-driven tests cover each category boundary, both unit systems, invalid measurements, mixed-unit rejection, and JSON serialisation.
