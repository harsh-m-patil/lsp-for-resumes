package analysis

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/harsh-m-patil/ats-optimus-prime-lsp/lsp"
)

var (
	bulletNoDigitsRE = regexp.MustCompile(`^\s*[-*•]\s*[^0-9%$]*$`)
	firstPersonRE    = regexp.MustCompile(`(?i)\b(I|my|me|we|our)\b`)
	techSkillHintRE  = regexp.MustCompile(`(?i)\b(python|javascript|typescript|java|golang|go\b|react|aws|kubernetes|sql)\b`)
	githubRE         = regexp.MustCompile(`(?i)github\.com/[\w-]+`)
)

type verbOccurrence struct {
	line  int
	start int
	end   int
	verb  string
}

func Analyze(text string) []lsp.Diagnostic {
	lines := strings.Split(text, "\n")
	var out []lsp.Diagnostic
	freq := map[string][]verbOccurrence{}

	for row, line := range lines {
		lower := strings.ToLower(line)
		if bulletNoDigitsRE.MatchString(strings.TrimRight(line, " \t")) && len(strings.TrimSpace(line)) > 4 {
			out = append(out, diag(row, 0, len([]rune(line)), CodeNoMetrics, 2,
				"Bullet has no numbers or metrics. Add scale, %, time, or revenue impact."))
		}

		if len(line) > 200 && strings.HasPrefix(strings.TrimSpace(line), "-") {
			out = append(out, diag(row, 0, len([]rune(line)), CodeBulletLength, 3,
				fmt.Sprintf("Long bullet (%d chars). Consider splitting for readability.", len(line))))
		}

		for _, rule := range weakPhrases {
			appendPhraseDiags(&out, row, line, rule)
		}
		for _, rule := range cliches {
			appendPhraseDiags(&out, row, line, rule)
		}
		for _, rule := range nonStandardHeaders {
			appendPhraseDiags(&out, row, line, rule)
		}
		for _, rule := range passivePatterns {
			appendPhraseDiags(&out, row, line, rule)
		}

		for _, loc := range firstPersonRE.FindAllStringIndex(line, -1) {
			start := indexToUTF16Offset(line, loc[0])
			end := indexToUTF16Offset(line, loc[1])
			out = append(out, diag(row, start, end, CodeFirstPerson, 3,
				"Avoid first-person pronouns in bullets; lead with a strong verb."))
		}

		if strings.Contains(line, "\t") {
			out = append(out, diag(row, 0, len([]rune(line)), CodeATSFormat, 2,
				"Tab characters often break ATS parsers. Use spaces and a single-column layout."))
		}
		if strings.Contains(line, "|") && strings.Count(line, "|") >= 2 {
			out = append(out, diag(row, strings.Index(line, "|"), len([]rune(line)), CodeATSFormat, 2,
				"Table-style pipes confuse many ATS parsers. Use plain lines instead."))
		}
		if containsEmoji(line) {
			out = append(out, diag(row, 0, len([]rune(line)), CodeATSFormat, 2,
				"Emojis and icon fonts are risky for ATS. Keep text plain."))
		}
		if strings.Contains(line, "█") || strings.Contains(strings.ToLower(line), "skill bar") {
			out = append(out, diag(row, 0, len([]rune(line)), CodeATSFormat, 2,
				"Skill bars and progress blocks are not ATS-friendly. Use a comma-separated skills list."))
		}

		for _, verb := range actionVerbs {
			search := lower
			offset := 0
			for {
				idx := strings.Index(search, verb)
				if idx < 0 {
					break
				}
				byteStart := offset + idx
				freq[verb] = append(freq[verb], verbOccurrence{
					line:  row,
					start: indexToUTF16Offset(line, byteStart),
					end:   indexToUTF16Offset(line, byteStart+len(verb)),
					verb:  verb,
				})
				advance := idx + len(verb)
				offset += advance
				search = search[advance:]
			}
		}
	}

	for verb, occs := range freq {
		if len(occs) <= 2 {
			continue
		}
		for _, occ := range occs {
			out = append(out, diag(occ.line, occ.start, occ.end, CodeOverusedVerb, 2,
				fmt.Sprintf("'%s' appears %d times. Vary verbs or emphasize different skills.", verb, len(occs))))
		}
	}

	if techSkillHintRE.MatchString(text) && !githubRE.MatchString(text) {
		end := len([]rune(lines[0]))
		if end == 0 && len(lines) > 1 {
			end = len([]rune(lines[1]))
		}
		out = append(out, diag(0, 0, end, CodeMissingTechLink, 3,
			"Technical skills detected but no GitHub link. Add github.com/username near contact info."))
	}

	return out
}

func appendPhraseDiags(out *[]lsp.Diagnostic, row int, line string, rule phraseRule) {
	idx := strings.Index(strings.ToLower(line), rule.phrase)
	if idx < 0 {
		return
	}
	r := subrangeOnLine(row, line, rule.phrase, idx)
	*out = append(*out, lsp.Diagnostic{
		Range:    r,
		Severity: 2,
		Source:   "Resume Tips",
		Code:     rule.code,
		Message:  rule.message,
	})
}

func diag(line, start, end int, code string, severity int, msg string) lsp.Diagnostic {
	return lsp.Diagnostic{
		Range:    LineRange(line, start, end),
		Severity: severity,
		Source:   "Resume Tips",
		Code:     code,
		Message:  msg,
	}
}

func containsEmoji(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII && (unicode.Is(unicode.So, r) || (r >= 0x1F300 && r <= 0x1FAFF)) {
			return true
		}
	}
	return false
}

func diagnosticAt(diagnostics []lsp.Diagnostic, pos lsp.Position) *lsp.Diagnostic {
	for i := range diagnostics {
		d := &diagnostics[i]
		if positionInRange(pos, d.Range) {
			return d
		}
	}
	return nil
}

func positionInRange(pos lsp.Position, r lsp.Range) bool {
	if pos.Line < r.Start.Line || pos.Line > r.End.Line {
		return false
	}
	if pos.Line == r.Start.Line && pos.Character < r.Start.Character {
		return false
	}
	if pos.Line == r.End.Line && pos.Character > r.End.Character {
		return false
	}
	return true
}
