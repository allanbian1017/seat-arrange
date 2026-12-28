# The server's commands. Run them here, or from anywhere else with: make -C server test

LINT = GOTOOLCHAIN=$$(go env GOVERSION) go run \
	github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$$(cat .golangci-lint-version)

# Added to every go test, such as: make test FLAGS=-race
FLAGS =

RECORD = -coverpkg=./... -coverprofile=../coverage/server

.PHONY: help test test-quick lint format mocks build coverage

help: ## show this list
	@awk -F ':.*## ' '/^[a-z-]+:.*## / {printf "make %-11s %s\n", $$1, $$2}' Makefile

# Twice, because the sign-in for tests is only in a program built with -tags dev.
test: ## run every test on a local Firestore, which needs Java 21 or later
	./firestore.sh sh -c 'go test $(FLAGS) ./... && go test -tags dev $(FLAGS) . ./handler'

test-quick: ## run the tests that need no database, in about a second
	go test $(FLAGS) ./domain/... ./usecase ./handler

lint: ## check the style; the first run builds the linter
	$(LINT) run

format: ## fix the layout
	$(LINT) fmt

mocks: ## make the mocks again, after changing an interface
	go generate ./...

build: ## build the program as it is on the real site
	go build .

coverage: ## run every test, and record in ../coverage what they use
	mkdir -p ../coverage/server
	./firestore.sh sh -c 'go test $(RECORD)/real.txt ./... && go test -tags dev $(RECORD)/dev.txt . ./handler'
