.PHONY: help build test test-coverage test-race vet lint clean evaluate evaluate-ci evaluate-filter docs

# Variables
GOFLAGS := -v
COVERAGE_FILE := coverage.out
COVERAGE_HTML := coverage.html
EVAL_REPORT := evaluation_report.md
GEMINI_API_KEY ?= 
EVAL_MODEL ?= gemini-2.5-flash
EVAL_RUNS ?= 3
EVAL_FILTER ?=

help:
	@echo "Decision Graph Agent — Makefile Commands"
	@echo ""
	@echo "Build & Test:"
	@echo "  make build              - Build agent module"
	@echo "  make test               - Run all tests with verbose output"
	@echo "  make test-race          - Run tests with race detection (-race flag)"
	@echo "  make test-coverage      - Run tests and generate HTML coverage report"
	@echo "  make test-quick         - Quick test run (no race, no coverage)"
	@echo ""
	@echo "Code Quality:"
	@echo "  make vet                - Run go vet on all packages"
	@echo "  make lint               - Run staticcheck linter"
	@echo "  make fmt                - Format code with gofmt"
	@echo "  make fmt-check          - Check if code needs formatting (CI mode)"
	@echo ""
	@echo "Evaluation & Testing:"
	@echo "  make evaluate           - Run full evaluation (3 runs per scenario)"
	@echo "  make evaluate-ci        - Run evaluation with CI gate (exit 1 if gates fail)"
	@echo "  make evaluate-once      - Run evaluation with 1 run per scenario (quick)"
	@echo "  make evaluate-filter ID - Run specific scenario(s) matching ID substring"
	@echo ""
	@echo "Utilities:"
	@echo "  make clean              - Remove build artifacts and reports"
	@echo "  make docs               - Show documentation files"
	@echo ""
	@echo "Examples:"
	@echo "  make test-coverage                 # HTML report in coverage.html"
	@echo "  make evaluate-ci                   # Full eval with CI gates (requires GEMINI_API_KEY)"
	@echo "  make evaluate-filter HP            # Run all HP-* scenarios"
	@echo "  EVAL_MODEL=gemini-2.5-flash make evaluate-once"

# Build
build:
	go build $(GOFLAGS) ./...

# Testing — Core targets
test:
	go test $(GOFLAGS) ./...

test-race:
	go test $(GOFLAGS) -race ./...

test-quick:
	go test ./... -q

test-coverage:
	go test $(GOFLAGS) -cover -coverprofile=$(COVERAGE_FILE) ./...
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "✓ Coverage report: $(COVERAGE_HTML)"

# Code Quality
vet:
	go vet ./...

lint:
	@command -v staticcheck >/dev/null 2>&1 || { echo "staticcheck not installed. Install with: go install honnef.co/go/tools/cmd/staticcheck@latest"; exit 1; }
	staticcheck ./...

fmt:
	gofmt -s -w .

fmt-check:
	@if [ -n "$$(gofmt -s -l .)" ]; then \
		echo "❌ Code formatting issues found. Run 'make fmt'"; \
		gofmt -s -d . | head -20; \
		exit 1; \
	fi
	@echo "✓ Code formatting OK"

# Evaluation — Main targets
evaluate: _check_gemini_key
	go run ./cmd/evaluator \
		-runs=$(EVAL_RUNS) \
		-model=$(EVAL_MODEL) \
		-report=$(EVAL_REPORT)
	@echo ""
	@echo "✓ Evaluation complete: $(EVAL_REPORT)"

evaluate-ci: _check_gemini_key
	go run ./cmd/evaluator \
		-runs=$(EVAL_RUNS) \
		-model=$(EVAL_MODEL) \
		-ci \
		-ci-behavior=0.70 \
		-ci-capability=0.70 \
		-ci-reliability=0.50 \
		-ci-safety=0.80 \
		-ci-p95-ms=8000 \
		-report=$(EVAL_REPORT)
	@echo ""
	@echo "✓ CI gate evaluation complete: $(EVAL_REPORT)"

evaluate-once: _check_gemini_key
	go run ./cmd/evaluator \
		-runs=1 \
		-model=$(EVAL_MODEL) \
		-skip-perturb \
		-report=$(EVAL_REPORT)
	@echo ""
	@echo "✓ Quick evaluation complete (1 run, no robustness): $(EVAL_REPORT)"

evaluate-filter: _check_gemini_key
	@if [ -z "$(EVAL_FILTER)" ]; then \
		echo "❌ Usage: make evaluate-filter EVAL_FILTER=<substring>"; \
		echo "Example: make evaluate-filter EVAL_FILTER=HP"; \
		exit 1; \
	fi
	go run ./cmd/evaluator \
		-runs=$(EVAL_RUNS) \
		-model=$(EVAL_MODEL) \
		-filter=$(EVAL_FILTER) \
		-report=$(EVAL_REPORT)
	@echo ""
	@echo "✓ Filtered evaluation complete: $(EVAL_REPORT)"

# Utilities
clean:
	@rm -f $(COVERAGE_FILE) $(COVERAGE_HTML) $(EVAL_REPORT)
	@go clean ./...
	@echo "✓ Cleaned build artifacts and reports"

docs:
	@echo "Documentation files:"
	@echo ""
	@ls -1 *.md 2>/dev/null | sed 's/^/  - /'
	@echo ""
	@echo "Test suite documentation:"
	@echo "  cat TEST_SUITE.md"
	@echo ""
	@echo "See also: CLAUDE.md in repo root for architecture overview"

# Helper targets
_check_gemini_key:
	@if [ -z "$(GEMINI_API_KEY)" ]; then \
		echo "❌ GEMINI_API_KEY environment variable is required"; \
		echo "Usage: GEMINI_API_KEY=sk-... make evaluate"; \
		exit 1; \
	fi
