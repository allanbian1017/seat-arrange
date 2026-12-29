# The server's commands. Run them here, or from anywhere else with: make -C server test

LINTER = .bin/golangci-lint

# Added to every go test, such as: make test FLAGS=-race
FLAGS =

RECORD = -coverpkg=./... -coverprofile=../coverage/server

.PHONY: help test test-quick lint format mocks build coverage

help: ## show this list
	@awk -F ':.*## ' '/^[a-z-]+:.*## / {printf "make %-11s %s\n", $$1, $$2}' Makefile

# Twice, because the sign-in for tests is only in a program built with -tags dev.
test: ## run every test on a local Firestore, which needs Java 21 or later
	cd conventions && go test $(FLAGS) ./...
	./firestore.sh sh -c 'go test $(FLAGS) ./... && go test -tags dev $(FLAGS) . ./handler'

test-quick: ## run the tests that need no database, in about a second
	go test $(FLAGS) ./domain/... ./usecase ./handler

lint: $(LINTER) ## check the style and our own rules; the first run builds the linter
	$(LINTER) run
	cd conventions && ../$(LINTER) run

format: $(LINTER) ## fix the layout
	$(LINTER) fmt

# Built again when its version or one of our rules has changed. It needs the server's version of Go.
$(LINTER): .custom-gcl.yml .golangci-lint-version $(filter-out %_test.go,$(wildcard conventions/*))
	grep -q "^version: $$(cat .golangci-lint-version) " .custom-gcl.yml
	GOTOOLCHAIN=$$(go env GOVERSION) go run \
		github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$$(cat .golangci-lint-version) custom

mocks: ## make the mocks again, after changing an interface
	go generate ./...

build: ## build the program as it is on the real site
	go build .

coverage: ## run every test, and record in ../coverage what they use
	cd conventions && go test ./...
	mkdir -p ../coverage/server
	./firestore.sh sh -c 'go test $(RECORD)/real.txt ./... && go test -tags dev $(RECORD)/dev.txt . ./handler'
