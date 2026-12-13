# Make file for go package
# Last changes:
#  - 2026.03.13-15: add test cover
#  - 2026.04.24: add GODEBUG export
#  - 2026.05.03: add go generate
	
export GODEBUG = asyncpreemptoff=1

.PHONY: all fmt simplify vet test clean doc readme readme-check

all: generate fmt simplify vet test doc

generate: api_generated.go

api_generated.go:
	go generate

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet

test:
	go test -race -cover -v -coverprofile=test-cover.out -covermode=atomic #./...
	@#go test	-bench=. -benchmem ./...
	@go tool cover -html=test-cover.out -o test-cover.html
	@#go tool cover -func=test-cover.out | grep total
	@rm -f test-cover.out

clean:
	rm -f api_generated.go
	rm -f README.txt
	rm -f README.md
	rm -f test-cover.out
	rm -f test-cover.html

# README пакета генерируется из go doc (REGULATION §2.8):
# README.md — ai-rnd/tools/godocmd, README.txt — go doc -all.
AI_RND  ?= $(HOME)/work/ai-rnd
GODOCMD ?= $(AI_RND)/bin/godocmd

doc: readme

readme:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@"$(GODOCMD)" -o README.md
	@go doc -all . > README.txt

readme-check:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@"$(GODOCMD)" -o README.md -check
	@go doc -all . | cmp -s - README.txt || { echo "README.txt устарел (make readme)"; exit 1; }

