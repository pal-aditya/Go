.DEFAULT_GOAL:=gobuild
staticcheck:
	staticcheck cmd/students-api/main.go
.PHONY:staticcheck

linter:staticcheck
	golangci-lint run
.PHONY:linter

imports:linter
	goimports -l -w cmd/students-api/main.go
.PHONY:imports

gobuild:imports
	go run cmd/students-api/main.go -config config/local.yml
.PHONY:gobuild