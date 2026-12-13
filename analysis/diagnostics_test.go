package analysis

import (
	"strings"
	"testing"
)

func TestAnalyze_weakPhraseAndMetrics(t *testing.T) {
	text := "- Responsible for managing the team\n- Helped with customer tickets\n"
	diags := Analyze(text)
	if len(diags) < 2 {
		t.Fatalf("expected multiple diagnostics, got %d", len(diags))
	}
	codes := map[string]bool{}
	for _, d := range diags {
		codes[d.Code] = true
	}
	if !codes[CodeWeakPhrase] && !codes[CodePassiveVoice] {
		t.Fatalf("expected weak phrase diagnostics, got %#v", codes)
	}
	if !codes[CodeNoMetrics] {
		t.Fatal("expected no-metrics diagnostics on bullets without numbers")
	}
}

func TestAnalyze_overusedVerb(t *testing.T) {
	text := strings.Repeat("- Developed feature X\n", 4)
	diags := Analyze(text)
	found := false
	for _, d := range diags {
		if d.Code == CodeOverusedVerb {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected overused verb diagnostic")
	}
}

func TestAnalyze_atsFormatTable(t *testing.T) {
	text := "Name | Email | Phone\n"
	diags := Analyze(text)
	for _, d := range diags {
		if d.Code == CodeATSFormat {
			return
		}
	}
	t.Fatal("expected ATS format warning for pipe table")
}