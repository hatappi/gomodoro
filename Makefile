export

# CI also reads the version from this line.
GOLANGCI_LINT_VERSION=v2.16.0

GIT_HASH=$(shell git rev-parse --short HEAD)

GOBIN:=${PWD}/bin
PATH:=${GOBIN}:${PATH}

dependencies:
	go mod download
	go mod tidy

build:
	go build \
	  -ldflags "-X github.com/hatappi/gomodoro/cmd.commit=${GIT_HASH}" \
	  -o ./dist/gomodoro

.PHONY: tools
tools:
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/${GOLANGCI_LINT_VERSION}/install.sh | sh -s -- -b ${GOBIN} ${GOLANGCI_LINT_VERSION}

.PHONY: lint
lint:
	@${GOBIN}/golangci-lint run ./...

.PHONY: lint-fix
lint-fix:
	@${GOBIN}/golangci-lint run --fix ./...

.PHONY: test
test:
	@go test -race ./...

.PHONY: gen
gen:
	@go generate ./...
