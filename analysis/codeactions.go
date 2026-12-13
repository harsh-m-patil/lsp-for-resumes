package analysis

import (
	"strings"

	"github.com/harsh-m-patil/ats-optimus-prime-lsp/lsp"
)

func codeActionsFor(uri, text string, ctxDiags []lsp.Diagnostic) []lsp.CodeAction {
	var actions []lsp.CodeAction
	lines := strings.Split(text, "\n")

	for _, d := range ctxDiags {
		switch d.Code {
		case CodeWeakPhrase, CodePassiveVoice:
			if a := replacePhraseAction(uri, lines, d); a != nil {
				actions = append(actions, *a)
			}
		case CodeOverusedVerb:
			if a := synonymVerbAction(uri, lines, d, text); a != nil {
				actions = append(actions, *a)
			}
		case CodeNoMetrics:
			if a := appendMetricPlaceholder(uri, lines, d); a != nil {
				actions = append(actions, *a)
			}
		case CodeMissingTechLink:
			actions = append(actions, insertLineAction(uri, 0, 0, 0,
				"Add GitHub contact line",
				"GitHub: github.com/your-username"))
		}
	}

	return actions
}

func replacePhraseAction(uri string, lines []string, d lsp.Diagnostic) *lsp.CodeAction {
	if d.Code == "" {
		return nil
	}
	line := lines[d.Range.Start.Line]
	lower := strings.ToLower(line)
	for _, rule := range append(weakPhrases, passivePatterns...) {
		if rule.code != d.Code {
			continue
		}
		idx := strings.Index(lower, rule.phrase)
		if idx < 0 || rule.replacement == "" {
			continue
		}
		r := subrangeOnLine(d.Range.Start.Line, line, rule.phrase, idx)
		return textEditAction(
			"Replace with stronger wording: "+rule.replacement,
			uri,
			r,
			replacementWithCase(line[idx:idx+len(rule.phrase)], rule.replacement),
		)
	}
	return nil
}

func synonymVerbAction(uri string, lines []string, d lsp.Diagnostic, doc string) *lsp.CodeAction {
	line := lines[d.Range.Start.Line]
	verbText := strings.ToLower(strings.TrimSpace(lineTextAtRange(line, d.Range)))
	syns, ok := actionSynonyms[verbText]
	if !ok {
		return nil
	}
	pick := firstUnusedSynonym(doc, syns)
	if pick == "" {
		return nil
	}
	return textEditAction(
		"Use synonym: "+pick,
		uri,
		d.Range,
		replacementWithCase(lineTextAtRange(line, d.Range), pick),
	)
}

func appendMetricPlaceholder(uri string, lines []string, d lsp.Diagnostic) *lsp.CodeAction {
	line := lines[d.Range.Start.Line]
	trimmed := strings.TrimRight(line, " \t")
	suffix := ", improving [metric] by [X%]"
	if strings.HasSuffix(trimmed, ".") {
		trimmed = strings.TrimSuffix(trimmed, ".") + suffix + "."
	} else {
		trimmed += suffix
	}
	return textEditAction(
		"Append metric placeholder",
		uri,
		LineRange(d.Range.Start.Line, 0, len([]rune(line))),
		trimmed,
	)
}

func insertLineAction(uri string, line, start, end int, title, newLine string) lsp.CodeAction {
	edit := map[string][]lsp.TextEdit{
		uri: {{
			Range:   LineRange(line, start, end),
			NewText: newLine + "\n",
		}},
	}
	return lsp.CodeAction{
		Title: title,
		Edit:  &lsp.WorkspaceEdit{Changes: edit},
	}
}

func textEditAction(title, uri string, r lsp.Range, newText string) *lsp.CodeAction {
	edit := map[string][]lsp.TextEdit{
		uri: {{Range: r, NewText: newText}},
	}
	return &lsp.CodeAction{
		Title: title,
		Edit:  &lsp.WorkspaceEdit{Changes: edit},
	}
}

func firstUnusedSynonym(doc string, syns []string) string {
	lower := strings.ToLower(doc)
	for _, s := range syns {
		if !strings.Contains(lower, s) {
			return s
		}
	}
	if len(syns) > 0 {
		return syns[0]
	}
	return ""
}

func lineTextAtRange(line string, r lsp.Range) string {
	runes := []rune(line)
	start := r.Start.Character
	end := r.End.Character
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return ""
	}
	return string(runes[start:end])
}

func replacementWithCase(old, repl string) string {
	if old == "" {
		return repl
	}
	if strings.ToUpper(old[:1]) == old[:1] {
		if len(repl) == 0 {
			return repl
		}
		return strings.ToUpper(repl[:1]) + repl[1:]
	}
	return repl
}