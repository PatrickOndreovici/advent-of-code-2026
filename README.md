# 🎄 Advent of Code 2026

![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go&logoColor=white)
![Stars](https://img.shields.io/badge/Stars%20%E2%AD%90-6%2F50-yellow?style=flat)
![Advent of Code](https://img.shields.io/badge/Advent%20of%20Code-2026-0f0f23?style=flat)
[![CI](https://github.com/PatrickOndreovici/advent-of-code-2026/actions/workflows/ci.yml/badge.svg)](https://github.com/PatrickOndreovici/advent-of-code-2026/actions/workflows/ci.yml)

My solutions for [Advent of Code 2026](https://adventofcode.com/2026), written in Go.

## ⭐ Progress

| Day | Stars | Part 1 | Time (P1) | Part 2 | Time (P2) |
| :-: | :-: | :-: | --: | :-: | --: |
| 01 | ⭐⭐ | [`part1.go`](day01/part1.go) | `0.70 ms` | [`part2.go`](day01/part2.go) | `0.32 ms` |
| 02 | ⭐⭐ | [`part1.go`](day02/part1.go) | `0.30 ms` | [`part2.go`](day02/part2.go) | `0.23 ms` |
| 03 | ⭐⭐ | [`part1.go`](day03/part1.go) | `0.29 ms` | [`part2.go`](day03/part2.go) | `5.88 ms` |

*Timings measured on Apple M4 · macOS · Go 1.27 (`darwin/arm64`).*

## 📁 Structure

```text
advent-of-code-2026/
├── .github/workflows/ci.yml   # GitHub Actions (go build + go vet + go test)
├── day01/
│   ├── main.go                # Entrypoint (runs & times part1 & part2)
│   ├── part1.go               # Part 1 solution
│   ├── part2.go               # Part 2 solution
│   └── input.txt              # Personal puzzle input (gitignored)
├── Makefile                   # Shortcuts for run / build / test / new day
└── go.mod
```

> [!NOTE]
> Personal puzzle inputs (`**/input.txt`) are gitignored per the [Advent of Code guidelines](https://adventofcode.com/about#faq_copying). To run a day locally, place your input in `dayXX/input.txt`.

## 🚀 Usage

```bash
# Run a specific day (prints results & execution times for Part 1 & Part 2)
make run DAY=01
# or directly:
go run ./day01

# Build & vet all solutions
make build
make vet

# Scaffold a new day (creates day02/main.go, part1.go, part2.go, input.txt)
make new DAY=02
```
