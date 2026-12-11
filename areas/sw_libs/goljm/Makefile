# 15 is SonarQube's default limit for cognitive complexity, and a common gocyclo limit.
COMPLEXITY_LIMIT := 15

.PHONY: all lint fmt-check vet complexity generate-check test

all: lint test

lint: fmt-check vet complexity generate-check

fmt-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w ."; exit 1; }

# Vet every platform, since each has its own library loader.
# FreeBSD stands in for the unsupported platforms: every file needs the platform build tag,
# so the package there has no files, not a part that fails to compile.
vet:
	GOOS=linux go vet ./...
	GOOS=darwin go vet ./...
	GOOS=windows go vet ./...
	@test -z "$$(GOOS=freebsd go list -e -f '{{join .GoFiles " "}}' .)" || \
		{ echo "add //go:build darwin || linux || windows to: $$(GOOS=freebsd go list -e -f '{{join .GoFiles " "}}' .)"; exit 1; }

complexity:
	go tool gocyclo -over $(COMPLEXITY_LIMIT) .
	go tool gocognit -over $(COMPLEXITY_LIMIT) .

# Fails if errors_generated.go doesn't match what internal/ljmheader/LabJackM.h generates.
generate-check:
	go generate ./...
	@git diff --exit-code -- errors_generated.go || { echo "commit the regenerated errors_generated.go"; exit 1; }

test:
	go test -race ./...
