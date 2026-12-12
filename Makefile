ACTIONLINT_VERSION ?= v1.7.12
GOVULNCHECK_VERSION ?= v1.11.0

.PHONY: bootstrap check test vet build fmt-check samples lint-actions vuln

bootstrap:
	go install github.com/rhysd/actionlint/cmd/actionlint@$(ACTIONLINT_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	@if ! command -v gh >/dev/null 2>&1; then \
		if command -v brew >/dev/null 2>&1; then \
			brew install gh; \
		else \
			printf 'Install GitHub CLI from https://cli.github.com/\n'; \
			exit 1; \
		fi; \
	fi

check: test vet build fmt-check lint-actions vuln
	go mod tidy -diff
	git diff --check

test:
	go test ./...

vet:
	go vet ./...

build:
	go build ./...

fmt-check:
	@files=$$(find . -type f -name '*.go' -not -path './.git/*' -not -path './vendor/*'); \
	unformatted=$$(gofmt -l $$files); \
	if [ -n "$$unformatted" ]; then \
		printf 'Unformatted Go files:\n%s\n' "$$unformatted"; \
		exit 1; \
	fi

samples:
	go test ./cmd/gen/... -count=1 -update

lint-actions:
	actionlint .github/workflows/*.yaml

vuln:
	govulncheck ./...
