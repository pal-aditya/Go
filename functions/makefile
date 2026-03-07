.DEFAULT_GOAL:= build
staticcheck:
	staticcheck main.go
.PHONY:staticcheck
lint:staticcheck
	golangci-lint run
.PHONY:lint
imports:lint
	goimports -l -w .
.PHONY:imports
build:imports
	go run main.go
.PHONY:build