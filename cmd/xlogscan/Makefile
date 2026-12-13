# Make file for go package xlogscan
# Last changes:
#  - 2026.11.27: создан

export GODEBUG = asyncpreemptoff=1
.PHONY: all fmt simplify vet test doc readme readme-check clean

all: fmt simplify vet test doc

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet ./...

test:
	go test -race -cover -coverprofile=test-cover.out -covermode=atomic
	@go tool cover -html=test-cover.out -o test-cover.html
	@rm -f test-cover.out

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

clean:
	rm -f README.txt README.md test-cover.out test-cover.html
