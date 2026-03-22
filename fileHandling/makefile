.DEFAULT_GOAL:=gobuild
staticcheck:
	staticcheck main.go
lint:staticcheck
	golangci-lint run
goimports:lint
	go import -l -w .
gobuild:goimports
	go run main.go