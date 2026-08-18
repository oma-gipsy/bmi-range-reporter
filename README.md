# bmi-range-reporter

BMI range reporter for quick metric or imperial checks. The CLI validates one unit system at a time and maps the index to a standard category.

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

## Tests

```sh
go test ./...
```

Table-driven tests cover both unit systems, invalid measurements, and category boundaries.
