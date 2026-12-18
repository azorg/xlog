// File: "audit_process_test.go"
// Process checks for external audit (ai-rnd REGULATION §5.16).

package xlog

import (
	"os"
	"strings"
	"testing"
)

func readProcessFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// spec: REQ-AUD-001, REQ-AUD-002, REQ-AUD-004
func Test_Process_ExternalAuditTemplates(t *testing.T) {
	want := map[string][]string{
		"templates/external-audit.md": {
			"Учёт сессий", "План мероприятий", "первопричина", "upstream",
		},
		"templates/external-audit-report.md": {
			"AUDIT-REPORT-SHA256", "4.1", "Заимствованный код", "upstream",
		},
	}
	for name, tokens := range want {
		text := readProcessFile(t, name)
		for _, tok := range tokens {
			if !strings.Contains(text, tok) {
				t.Errorf("%s: missing %q", name, tok)
			}
		}
	}
}

// spec: REQ-AUD-003
func Test_Process_BugTemplateUpstream(t *testing.T) {
	text := readProcessFile(t, "templates/bug.md")
	for _, tok := range []string{
		"Классификация", "UPSTREAM", "CORE", "MIXED",
		"Исходный заимствованный код", "Затронут ли исходный",
		"Уместно ли", "Вывод:",
	} {
		if !strings.Contains(text, tok) {
			t.Errorf("templates/bug.md: missing %q", tok)
		}
	}
}

// EOF: "audit_process_test.go"
