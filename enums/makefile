.DEFAULT_GOAL:=gobuild
staticcheck:
	staticcheck main.go
lint:
	golangci-lint run
imports:
	goimports -l -w .
gobuild:
	go run main.go
