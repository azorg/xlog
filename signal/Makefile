.PHONY: all fmt simplify vet test clean doc readme readme-check

all: fmt simplify vet doc test

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go

vet:
	go vet

test:
	go test

clean:
	@#rm -f README.*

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

