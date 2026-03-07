.DEFAULT_GOAL:=build
goimport:
	goimports -l -w .
.PHONY:goimport
staticcheck: goimport
	staticcheck main.go
.PHONY:staticcheck
build: staticcheck
	go run main.go
.PHONY:build