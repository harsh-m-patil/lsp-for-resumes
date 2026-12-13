package analysis

import (
	"fmt"
	"strings"

	"github.com/harsh-m-patil/ats-optimus-prime-lsp/lsp"
)

type State struct {
	Documents map[string]string
	// uri -> last published diagnostics
	Diagnostics map[string][]lsp.Diagnostic
}

func NewState() State {
	return State{
		Documents:   map[string]string{},
		Diagnostics: map[string][]lsp.Diagnostic{},
	}
}

func (s *State) OpenDocument(uri, text string) []lsp.Diagnostic {
	s.Documents[uri] = text
	d := Analyze(text)
	s.Diagnostics[uri] = d
	return d
}

func (s *State) UpdateDocument(uri, text string) []lsp.Diagnostic {
	return s.OpenDocument(uri, text)
}

func (s *State) CloseDocument(uri string) {
	delete(s.Documents, uri)
	delete(s.Diagnostics, uri)
}

func (s *State) Hover(id int, uri string, position lsp.Position) lsp.HoverResponse {
	text := s.Documents[uri]
	lines := strings.Split(text, "\n")
	content := "Resume Tips (ATS Optimus Prime LSP). Full reference: docs/GUIDANCE.md"
	if position.Line >= 0 && position.Line < len(lines) {
		content += fmt.Sprintf("\n\n**Line %d:** %s", position.Line+1, strings.TrimSpace(lines[position.Line]))
	}
	if d := diagnosticAt(s.Diagnostics[uri], position); d != nil {
		content += fmt.Sprintf("\n\n**%s:** %s\n\n%s", d.Code, d.Message, tipForCode(d.Code))
	}
	return lsp.HoverResponse{
		Response: lsp.Response{RPC: "2.0", ID: &id},
		Result:   lsp.HoverResult{Contents: content},
	}
}

func (s *State) Definition(id int, uri string, position lsp.Position) lsp.DefinitionResponse {
	// Jump to document start as a placeholder "outline" navigation target.
	return lsp.DefinitionResponse{
		Response: lsp.Response{RPC: "2.0", ID: &id},
		Result: lsp.Location{
			URI:   uri,
			Range: LineRange(0, 0, 0),
		},
	}
}

func (s *State) TextDocumentCodeAction(id int, uri string, ctx lsp.CodeActionContext) lsp.TextDocumentCodeActionResponse {
	text := s.Documents[uri]
	actions := codeActionsFor(uri, text, ctx.Diagnostics)
	return lsp.TextDocumentCodeActionResponse{
		Response: lsp.Response{RPC: "2.0", ID: &id},
		Result:   actions,
	}
}

func (s *State) TextDocumentCompletion(id int, uri string, pos lsp.Position) lsp.CompletionResponse {
	line := ""
	if doc, ok := s.Documents[uri]; ok {
		lines := strings.Split(doc, "\n")
		if pos.Line >= 0 && pos.Line < len(lines) {
			line = lines[pos.Line]
		}
	}
	prefix := strings.ToLower(strings.TrimSpace(line))
	items := []lsp.CompletionItem{}
	for _, v := range completionVerbs {
		if prefix == "" || strings.HasPrefix(strings.ToLower(v), strings.TrimPrefix(prefix, "- ")) {
			items = append(items, lsp.CompletionItem{
				Label:         v,
				Detail:        "Strong action verb",
				Documentation: "Lead with impact, then add metrics (X–Y–Z).",
			})
		}
	}
	return lsp.CompletionResponse{
		Response: lsp.Response{RPC: "2.0", ID: &id},
		Result:   items,
	}
}