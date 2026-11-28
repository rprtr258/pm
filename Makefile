RED    := $(shell tput -Txterm setaf 1)
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
BLUE   := $(shell tput -Txterm setaf 4)
VIOLET := $(shell tput -Txterm setaf 5)
CYAN   := $(shell tput -Txterm setaf 6)
WHITE  := $(shell tput -Txterm setaf 7)
RESET  := $(shell tput -Txterm sgr0)

PM := go run main.go

CURDIR=$(shell pwd)
BINDIR=${CURDIR}/bin

GOLANGCILINTVER=2.13.2
GOLANGCILINTBIN=${BINDIR}/golangci-lint_${GOLANGCILINTVER}

GOCRITICVER=v0.15.0
GOCRITICBIN=${BINDIR}/gocritic_${GOCRITICVER}

GORELEASERVER=v2.20.3
GORELEASERBIN=${BINDIR}/goreleaser_${GORELEASERVER}

GOTESTSUM=go run gotest.tools/gotestsum@latest
BUN=bun
REFLEX=go run github.com/cespare/reflex@latest


.PHONY: help
help: # show list of all commands
	@awk 'BEGIN {FS = ":.*?# "} { \
		if (/^[/%.a-zA-Z0-9_-]+:.*?#.*$$/) \
			{ printf "  ${YELLOW}%-30s${RESET}${WHTIE}%s${RESET}\n", $$1, $$2} \
		else if (/^## .*$$/) \
			{ printf "${CYAN}%s:${RESET}\n", substr($$1,4)} \
		}' $(MAKEFILE_LIST)

bindir:
	@mkdir -p ${BINDIR}



## Development

bump: # bump dependencies
	go get -u ./...
	go mod tidy

todo: # check todos
	rg 'TODO' --glob '**/*.go' || echo 'All done!'

fmt: # run formatters
	@go install mvdan.cc/gofumpt@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/incu6us/goimports-reviser/v3@latest
	go fmt ./...
	gofumpt -l -w .
	goimports-reviser ./...
	# go run -mod=mod golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment -fix ./... || \
	# go run -mod=mod golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment -fix ./... || \
	# go run -mod=mod golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment -fix ./... || \
	# go run -mod=mod golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment -fix ./... || \
	# go run -mod=mod golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment -fix ./...
	go mod tidy

run-task: # TODO: remove # run "long running" task
	${PM} run --name qmen24-$(date +'%H:%M:%S') sleep 10


## CI

install-linter: bindir
	@test -f ${GOLANGCILINTBIN} || (\
		wget https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCILINTVER}/golangci-lint-${GOLANGCILINTVER}-linux-amd64.tar.gz -O ${GOLANGCILINTBIN}.tar.gz && \
		tar xvf ${GOLANGCILINTBIN}.tar.gz -C ${BINDIR} && \
		mv ${BINDIR}/golangci-lint-${GOLANGCILINTVER}-linux-amd64/golangci-lint ${GOLANGCILINTBIN} && \
		rm -rf ${BINDIR}/${GOLANGCILINTBIN}.tar.gz ${BINDIR}/golangci-lint-${GOLANGCILINTVER}-linux-amd64 \
	)
	@test -f ${GOCRITICBIN} || (\
		env GOPATH=${BINDIR} go install github.com/go-critic/go-critic/cmd/gocritic@${GOCRITICVER} && \
		mv ${BINDIR}/bin/gocritic ${GOCRITICBIN} && \
		rmdir ${BINDIR}/bin \
	)
	@test -f ${GORELEASERBIN} || (\
		wget https://github.com/goreleaser/goreleaser/releases/download/${GORELEASERVER}/goreleaser_Linux_x86_64.tar.gz -O ${GORELEASERBIN}.tar.gz && \
		tar xvf ${GORELEASERBIN}.tar.gz -C ${BINDIR} goreleaser && \
		mv ${BINDIR}/goreleaser ${GORELEASERBIN} && \
		rm -f ${GORELEASERBIN}.tar.gz \
	)


lint-go: install-linter # run go linter
	@${GOLANGCILINTBIN} run ./...
	@${GOCRITICBIN} check -enableAll -disable='rangeValCopy,hugeParam,unnamedResult,importShadow,commentedOutCode' ./...

lint-goreleaser: install-linter # run goreleaser linter
	@${GORELEASERBIN} check

lint-arch: # check package dependency rules (.go-arch-lint.yml)
	go tool go-arch-lint check

lint: lint-go lint-arch lint-goreleaser # run all linters

.PHONY: docs
docs: # generate docs
	${BUN} run ./docs/main.ts

docs-watch: # watch docs
	${REFLEX} -r 'docs/.*' -- $(MAKE) docs

## Test

test: # run tests
	rm -rf .coverdata
	mkdir .coverdata
	GOCOVERDIR=../.coverdata ${GOTESTSUM} --format dots-v2 ./...
	go tool covdata percent -i=.coverdata

test-e2e: # run integration tests
	rm -rf .coverdata
	mkdir .coverdata
	GOCOVERDIR=../.coverdata ${GOTESTSUM} --format dots-v2 ./e2e/...
	go tool covdata percent -i=.coverdata

test-e2e-docker: # run integration tests in docker
	docker build -t pm-e2e --file e2e/Dockerfile .
	docker run pm-e2e
