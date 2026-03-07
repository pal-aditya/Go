.DEFAULT_GOAL:=gobuild
staticcheck:
	staticcheck main.go
.PHONY:staticcheck
goimport:staticcheck
	goimports -l -w .
PHONY:goimport
golangci:staticcheck
	golangci-lint run
gobuild:golangci
	go run main.go
PHONY:gobuild
