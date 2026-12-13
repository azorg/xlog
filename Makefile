PRJ = github.com/azorg/xlog

# Version, git hash
VERSION_FILE := VERSION.txt
VERSION := `cat $(VERSION_FILE)`
GIT_HASH := `git rev-parse HEAD | head -c 7`
BUILD_TIME := `date '+%Y.%m.%d_%H:%M'`

LDFLAGS=-ldflags "-X=main.Version=$(VERSION) -X=main.GitHash=$(GIT_HASH) -X=main.BuildTime=$(BUILD_TIME)"
GCFLAGS= 

# Private repository (xlog)
#GIT_REPO := github.com/azorg
#XLOG := $(GIT_REPO)/xlog
#export GOPRIVATE=$(XLOG),$(XLOG)/signal

# Файлы отчёта о покрытии (вне git, см. .gitignore)
COVER_FILE := test-cover.out
COVER_HTML := test-cover.html

.PHONY: all generate fmt simplify vet test test-race cover clean distclean doc check gates fmt-check api-check api-write trace trace-check

all: fmt generate simplify vet doc xlogscan #test

generate: api_generated.go

api_generated.go:
	go generate

fmt:
	go fmt

simplify:
	gofmt -l -w -s *.go
	gofmt -l -w -s logx/*.go
	gofmt -l -w -s cmd/xlogscan/*.go

vet:
	go vet ./...

# check/gates - единый локальный гейт без перезаписи исходников.
check: fmt-check vet test api-check trace-check

gates: check

api-check:
	@bash scripts/api-snapshot.sh

api-write:
	@bash scripts/api-snapshot.sh --write

trace:
	@bash scripts/trace.sh --write

trace-check:
	@bash scripts/trace.sh

fmt-check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }

# test - прогон unit-тестов с отчётом о покрытии по ВСЕМ пакетам модуля.
# Печатает покрытие каждого пакета и итоговое, html-отчёт - в $(COVER_HTML).
test:
	go test -count=1 -cover -coverprofile=$(COVER_FILE) ./...
	@echo ">>> TOTAL coverage:"
	@go tool cover -func=$(COVER_FILE) | tail -n 1
	@go tool cover -html=$(COVER_FILE) -o $(COVER_HTML)
	@echo ">>> html report: $(COVER_HTML)"

# test-race - то же под -race (конкурентный код: буферы, RateLimiter,
# middleware, signal). Отчёт о покрытии пишется отдельным файлом.
test-race:
	go test -count=1 -race -cover -coverprofile=$(COVER_FILE) ./...
	@echo ">>> TOTAL coverage (race):"
	@go tool cover -func=$(COVER_FILE) | tail -n 1

# cover - только покрытие по готовому профилю (быстро, без прогона тестов).
cover:
	@test -f $(COVER_FILE) || { \
		echo "no $(COVER_FILE): run 'make test' first"; exit 1; }
	go tool cover -func=$(COVER_FILE) | tail -n 1

clean:
	rm -rf ./logs ./log
	rm -f $(COVER_FILE) $(COVER_HTML)
	rm -f ./xlogscan
	@#rm -f README.*

#prepare-git:
#	@echo ">>> prepare private ssh access"
#	@git config --global url."git@$(GIT_REPO):".insteadOf "https://$(GIT_REPO)/"

doc: README.txt README.md

README.txt: *.go
	go doc -all > README.txt

README.md: *.go ~/go/bin/gomarkdoc
	~/go/bin/gomarkdoc -o README.md

~/go/bin/gomarkdoc:
	go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest

xlogscan: *.go cmd/xlogscan/*.go
	@echo ">>> build $@"
	@go build $(LDFLAGS) $(GCFLAGS) -o . $(PRJ)/cmd/xlogscan/

MSG ?= chore(auto): автоматические/механические правки

commit-local:
	git add -A
	git commit -m "$(MSG)"

commit: commit-local
	git push

