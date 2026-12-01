# Run `make check` before you push: it runs the same steps as CI.
BINARY  := hello-api
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)
IMAGE   ?= hello-api:dev
# Keep in sync with `version:` of golangci-lint-action in .github/workflows/ci.yml.
GOLANGCI_LINT_VERSION := 2.15.0

.PHONY: check fmt vet lint test tidy build run docker-build docker-run

check: tidy fmt vet lint test ## everything CI runs

fmt: ## fail if any file is not gofmt-ed
	@test -z "$$(gofmt -l .)" || { echo "needs gofmt:"; gofmt -l .; exit 1; }

vet:
	go vet ./...

lint: ## warns if your golangci-lint differs from the CI version
	@golangci-lint --version | grep -q "version $(GOLANGCI_LINT_VERSION) " || \
		echo "WARNING: local golangci-lint is not v$(GOLANGCI_LINT_VERSION) (the CI version); results may differ"
	golangci-lint run

test:
	go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

tidy: ## fail if go.mod/go.sum are not tidy
	go mod tidy -diff

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/hello-api

run: build
	./bin/$(BINARY)

docker-build:
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) -t $(IMAGE) .

docker-run:
	docker run --rm -p 8080:8080 $(IMAGE)
