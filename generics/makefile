.DEFAULT_GOAL:=gobuild
staticcheck:
	staticcheck main.go
lint:
	golangci-lint run main.go
imports:
	goimports -l -w .
gobuild:
	go run main.go
