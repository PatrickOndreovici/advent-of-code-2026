.PHONY: run build test vet new

DAY ?= 01

run: ## Run a specific day (e.g. make run DAY=01)
	go run ./day$(DAY)

build: ## Verify all solutions compile
	@go build -o /tmp/aoc-2026-build/ ./... && rm -rf /tmp/aoc-2026-build

test: ## Run all unit tests
	go test -v ./...

vet: ## Run go vet on all packages
	go vet ./...

new: ## Scaffold a new day (e.g. make new DAY=02)
	@if [ -d "day$(DAY)" ]; then \
		echo "day$(DAY) already exists!"; \
		exit 1; \
	fi
	@mkdir -p day$(DAY)
	@printf '%s\n' \
		'package main' \
		'' \
		'import (' \
		'	"fmt"' \
		'	"time"' \
		')' \
		'' \
		'func main() {' \
		'	fmt.Println("--- Part 1 ---")' \
		'	start := time.Now()' \
		'	part1()' \
		'	fmt.Printf("⏱️  %s\n\n", time.Since(start))' \
		'' \
		'	fmt.Println("--- Part 2 ---")' \
		'	start = time.Now()' \
		'	part2()' \
		'	fmt.Printf("⏱️  %s\n", time.Since(start))' \
		'}' \
		> day$(DAY)/main.go
	@printf '%s\n' \
		'package main' \
		'' \
		'import (' \
		'	"fmt"' \
		'	"os"' \
		')' \
		'' \
		'func part1() {' \
		'	path := "day$(DAY)/input.txt"' \
		'	dat, err := os.ReadFile(path)' \
		'	if err != nil {' \
		'		panic(err)' \
		'	}' \
		'	fmt.Println(len(dat))' \
		'}' \
		> day$(DAY)/part1.go
	@printf '%s\n' \
		'package main' \
		'' \
		'import (' \
		'	"fmt"' \
		'	"os"' \
		')' \
		'' \
		'func part2() {' \
		'	path := "day$(DAY)/input.txt"' \
		'	dat, err := os.ReadFile(path)' \
		'	if err != nil {' \
		'		panic(err)' \
		'	}' \
		'	fmt.Println(len(dat))' \
		'}' \
		> day$(DAY)/part2.go
	@touch day$(DAY)/input.txt
	@echo "Created day$(DAY)/"
