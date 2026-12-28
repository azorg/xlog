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

.PHONY: all generate fmt simplify vet test test-race cover clean distclean doc readme readme-check check gates fmt-check api-check api-write trace trace-check hooks audit code-docrefs secdev-check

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
check: fmt-check vet test api-check trace-check readme-check check-external sast-gate process-check idea-check code-docrefs

gates: check

# Хуки коммита и размера push (ai-rnd §5.11, §5.12.1): опция, ставится явно.
hooks:
	@chmod +x templates/githooks/*
	@git config core.hooksPath templates/githooks
	@echo "hooks: core.hooksPath=templates/githooks"

# Аудит по комплекту ai-rnd: отчёт и JSON (SKIP без комплекта).
AI_RND ?= $(HOME)/work/ai-rnd
audit:
	@if [ ! -x "$(AI_RND)/tools/ai-rnd-check.sh" ]; then \
	  echo "audit: SKIP — нет $(AI_RND)/tools/ai-rnd-check.sh (AI_RND=...)"; exit 0; fi
	@mkdir -p dist/audit
	@"$(AI_RND)/tools/ai-rnd-check.sh" --report dist/audit/report.md --json . > dist/audit/report.json
	@echo "audit: dist/audit/report.md"

# Реестр внешних модулей (REGULATION §2.10).
# Секреты и SAST с базой (REGULATION §6.4, §6.9).
sast-gate:
	@./scripts/sast-gate.sh

sast-update:
	@./scripts/sast-gate.sh --update

# История метрик (REGULATION §10, append-only).
metrics:
	@./scripts/quality-metrics.sh

# Релизные документы TXT/ODT/PDF (REGULATION §6.8).
docs:
	@./scripts/build-docs.sh $(ARGS)

check-external:
	@./scripts/check-external.sh

code-docrefs:
	@./scripts/code-docrefs.sh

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

# Пакетная документация: README.md и README.txt генерируются из go doc
# (REGULATION §2.8). README.md — ai-rnd/tools/godocmd (gomarkdoc выведен),
# README.txt — go doc -all (tools/readme-txt.sh). Исключения/флаги —
# godocmd.conf; свежесть обоих файлов проверяет readme-check.
AI_RND  ?= $(HOME)/work/ai-rnd
GODOCMD ?= $(AI_RND)/bin/godocmd
READMES ?= $(AI_RND)/tools/readme-txt.sh

doc: readme

readme:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@$(GODOCMD) -all -outdir . -links relative
	@bash "$(READMES)" .

readme-check:
	@test -x "$(GODOCMD)" || { echo "no $(GODOCMD): make -C $(AI_RND) godocmd"; exit 1; }
	@$(GODOCMD) -all -outdir . -links relative -check
	@bash "$(READMES)" --check .

xlogscan: *.go cmd/xlogscan/*.go
	@echo ">>> build $@"
	@go build $(LDFLAGS) $(GCFLAGS) -o . $(PRJ)/cmd/xlogscan/

MSG ?= chore: Внесены механические правки

commit-local:
	git add -A
	git commit -m "$(MSG)"

commit: commit-local
	git push

# Справка для первой реплики агента (ai-rnd §5.1): TODO, долг, планы,
# аудиты, ADR; порядок работ — §5.14b.
.PHONY: brief
brief:
	@AI_RND="$(abspath $(AI_RND))" bash scripts/brief.sh .

# ai-rnd 0.0.2: процессы и гейты (без комплекта — SKIP)
AI_RND ?= $(HOME)/work/ai-rnd
PLAN_SINCE ?= 4

.PHONY: ai-docs-check doc-ids-check backlog-check lessons-check template-refs section-refs brief-selftest presentation-check idea-pdf features-pdf
process-check: change-check plan-check decisions evidence-check debt-check debt-selftest changelog-check qa-check idea-check presentation-check audit-check secdev-check safe-go-scan ai-docs-check doc-ids-check backlog-check lessons-check template-refs section-refs brief-selftest

ai-docs-check:
	@python3 "$(AI_RND)/tools/ai_docs_check.py" --root .

template-refs:
	@python3 "$(AI_RND)/tools/check-template-refs.py" --root .

section-refs:
	@python3 "$(AI_RND)/tools/check-section-refs.py" --root .

brief-selftest:
	@AI_RND="$(abspath $(AI_RND))" bash scripts/brief.sh --self-test

presentation-check:
	@python3 scripts/check-presentations.py

safe-go-scan: ## детекторы безопасного Go (research 0018)
	@python3 scripts/safe-go-scan.py --root . --gate --baseline=doc/ai/quality/SAFE-GO-BASELINE.tsv

change-check: ## пакеты изменения SPEC
	@if [ -f "$(AI_RND)/tools/change_check.py" ]; then \
	  python3 "$(AI_RND)/tools/change_check.py" --check --root .; \
	else echo "change-check: SKIP (no ai-rnd)"; fi

plan-check: ## DoR, волны и findings новых планов
	@if [ -f "$(AI_RND)/tools/plan_check.py" ]; then \
	  python3 "$(AI_RND)/tools/plan_check.py" --check --since $(PLAN_SINCE) --root .; \
	else echo "plan-check: SKIP (no ai-rnd)"; fi

decisions: ## очередь решений класса B
	@if [ -f "$(AI_RND)/tools/decision_queue.py" ]; then \
	  python3 "$(AI_RND)/tools/decision_queue.py" --brief --root .; \
	else echo "decisions: SKIP (no ai-rnd)"; fi

evidence-check: ## пакет доказательств и STALE
	@if [ -f "$(AI_RND)/tools/evidence.py" ]; then \
	  python3 "$(AI_RND)/tools/evidence.py" check --root .; \
	else echo "evidence-check: SKIP (no ai-rnd)"; fi

changelog-check: ## CHANGELOG.md: новые записи сверху (CL-01)
	@if [ -f CHANGELOG.md ] && [ -f "$(AI_RND)/tools/check_changelog_order.py" ]; then \
	  python3 "$(AI_RND)/tools/check_changelog_order.py" --check CHANGELOG.md; \
	else echo "changelog-check: SKIP (no CHANGELOG/ai-rnd)"; fi

qa-check: ## протоколы qa/: обязательные поля (QA-01)
	@if [ -d doc/ai/qa ] && [ -f "$(AI_RND)/tools/protocol_check.py" ]; then \
	  python3 "$(AI_RND)/tools/protocol_check.py" --check --root .; \
	else echo "qa-check: SKIP (no qa/ai-rnd)"; fi

idea-check: ## IDEA↔SPEC: принципы, карта, отпечаток PDF
	@if [ -f IDEA.md ]; then \
		if [ -f "$(AI_RND)/tools/idea_check.py" ]; then \
			python3 "$(AI_RND)/tools/idea_check.py" --check --root .; \
		else echo "idea-check: FAIL: нет $(AI_RND)/tools/idea_check.py"; exit 1; fi; \
	else echo "idea-check: SKIP (no root IDEA.md)"; fi

backlog-check: ## реестр backlog: поля, статусы, сводка, индекс
	@python3 scripts/backlog_check.py --check --root .

lessons-check: ## реестр уроков doc/ai/lessons: поля, статусы, сводка, индекс
	@python3 scripts/lessons_check.py --check --root .
	@python3 scripts/lessons_check.py --self-test

doc-ids-check: ## строгие ID документов doc/ai (PREFIX-NNNN)
	@python3 scripts/doc_ids.py --check --root . --baseline doc/ai/quality/DOC-IDS.tsv

doc-ids-fix: ## автофикс однозначных ссылок ID (ручная)
	@python3 scripts/doc_ids.py --fix --root .

doc-ids-suggest: ## подозрительные голые номера без префикса
	@python3 scripts/doc_ids.py --suggest --root .

debt-check: ## реестр техдолга: формат, статусы, сводка, красный флаг (SPEC-T)
	@if [ -f "$(AI_RND)/tools/debt_check.py" ]; then \
	  python3 "$(AI_RND)/tools/debt_check.py" --check --root .; \
	else echo "debt-check: FAIL: нет $(AI_RND)/tools/debt_check.py"; exit 1; fi

debt-selftest: ## негативная фикстура гейта техдолга (AC-DEBT-02)
	@bash tests/debt-gate.sh

audit-check: ## процесс внешнего аудита и дефектов (REGULATION §5.16)
	@python3 scripts/audit-check.py

secdev-check: ## требования безопасной разработки (REGULATION §6.9)
	@python3 scripts/secdev-check.py

# Презентации xlog: версия, исходник и результат относятся к $(CURDIR), не к ai-rnd.
idea-pdf features-pdf: %-pdf:
	@python3 "$(AI_RND)/tools/build_features.py" --profile "$*" --root "$(CURDIR)"

trace-coverage: ## доля ID SPEC с тегом // spec: (метрика, не гейт)
	@python3 scripts/trace-coverage.py
