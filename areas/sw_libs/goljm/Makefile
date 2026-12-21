# 15 is SonarQube's default limit for cognitive complexity, and a common gocyclo limit.
COMPLEXITY_LIMIT := 15

.PHONY: all lint fmt-check vet complexity test

all: lint test

lint: fmt-check vet complexity

fmt-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w ."; exit 1; }

# Vet every platform, since each has its own library loader.
vet:
	GOOS=linux go vet ./...
	GOOS=darwin go vet ./...
	GOOS=windows go vet ./...

complexity:
	go tool gocyclo -over $(COMPLEXITY_LIMIT) .
	go tool gocognit -over $(COMPLEXITY_LIMIT) .

test:
	go test -race ./...
