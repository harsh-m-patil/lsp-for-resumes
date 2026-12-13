package analysis

// Stable diagnostic codes (see docs/GUIDANCE.md).
const (
	CodeNoMetrics       = "resume/no-metrics"
	CodeOverusedVerb    = "resume/overused-verb"
	CodeWeakPhrase      = "resume/weak-phrase"
	CodeCliche          = "resume/cliche"
	CodeFirstPerson     = "resume/first-person"
	CodePassiveVoice    = "resume/passive-voice"
	CodeATSFormat       = "resume/ats-format"
	CodeSectionHeader   = "resume/section-header"
	CodeBulletLength    = "resume/bullet-length"
	CodeMissingTechLink = "resume/missing-tech-link"
)

type phraseRule struct {
	phrase      string
	code        string
	message     string
	replacement string // optional quick-fix
}

var weakPhrases = []phraseRule{
	{
		phrase:      "responsible for",
		code:        CodeWeakPhrase,
		message:     "Duty-focused language. Lead with what you achieved (X-Y-Z: outcome, metric, action).",
		replacement: "Led",
	},
	{
		phrase:      "duties included",
		code:        CodeWeakPhrase,
		message:     "Lists duties instead of impact. Replace with a quantified achievement.",
		replacement: "Delivered",
	},
	{
		phrase:      "helped with",
		code:        CodeWeakPhrase,
		message:     "Vague contribution. State your action and measurable result.",
		replacement: "Contributed to",
	},
	{
		phrase:      "assisted with",
		code:        CodeWeakPhrase,
		message:     "Passive wording. Use a strong verb and quantify scale or outcome.",
		replacement: "Supported",
	},
	{
		phrase:      "worked on",
		code:        CodeWeakPhrase,
		message:     "Too vague for ATS and recruiters. Name the deliverable and result.",
		replacement: "Built",
	},
}

var cliches = []phraseRule{
	{phrase: "team player", code: CodeCliche, message: "Overused cliché. Show collaboration via a specific result instead."},
	{phrase: "hard worker", code: CodeCliche, message: "Replace with evidence: throughput, deadlines hit, or scale handled."},
	{phrase: "detail-oriented", code: CodeCliche, message: "Demonstrate precision with metrics (accuracy %, defect reduction, etc.)."},
	{phrase: "go-getter", code: CodeCliche, message: "Use a concrete achievement rather than a personality label."},
	{phrase: "think outside the box", code: CodeCliche, message: "Describe the innovation and its measurable impact."},
	{phrase: "synergy", code: CodeCliche, message: "Prefer plain language and a specific cross-functional outcome."},
}

var nonStandardHeaders = []phraseRule{
	{phrase: "where i've been", code: CodeSectionHeader, message: "Use a standard header: \"Professional Experience\" or \"Work Experience\" for ATS."},
	{phrase: "academic background", code: CodeSectionHeader, message: "Use \"Education\" so parsers recognize the section."},
	{phrase: "core competencies", code: CodeSectionHeader, message: "Use \"Skills\" or \"Technical Skills\" for better ATS parsing."},
	{phrase: "employment history", code: CodeSectionHeader, message: "\"Work Experience\" or \"Professional Experience\" is more widely parsed."},
}

var passivePatterns = []phraseRule{
	{
		phrase:      "was responsible for",
		code:        CodePassiveVoice,
		message:     "Passive voice. Start with a strong verb: \"Led…\", \"Managed…\", \"Delivered…\".",
		replacement: "Led",
	},
	{
		phrase:      "were tasked with",
		code:        CodePassiveVoice,
		message:     "Passive framing. Describe what you did and what changed.",
		replacement: "Delivered",
	},
	{
		phrase:      "was involved in",
		code:        CodePassiveVoice,
		message:     "Specify your role and outcome instead of involvement.",
		replacement: "Drove",
	},
}

var tipByCode = map[string]string{
	CodeNoMetrics: `**Quantify impact:** Add money, time, %, volume, or quality metrics.
Example: "Reduced deployment time by 40% (10d → 6d) by automating release checks."`,
	CodeOverusedVerb: `**Vary action verbs:** Repeating the same verb dulls impact.
Pick a synonym or rephrase to highlight a different skill.`,
	CodeWeakPhrase: `**Achievement-focused bullets:** Avoid duty language.
Use: Accomplished [X] as measured by [Y] by doing [Z].`,
	CodeCliche: `Recruiters skim in seconds. Replace buzzwords with one line of evidence.`,
	CodeFirstPerson: `Resume bullets are usually written without "I/my/we". Use implied first person: "Led team…"`,
	CodePassiveVoice: `Start with a power verb and put the result early when possible.`,
	CodeATSFormat: `**ATS-safe formatting:** Single column, simple bullets, no tables/emoji/skill bars.`,
	CodeSectionHeader: `**Standard section titles:** Work Experience, Education, Skills, Summary.`,
	CodeBulletLength: `Keep bullets scannable: ~1–2 lines (~120–180 characters). Split dense bullets.`,
	CodeMissingTechLink: `**Tech resumes**: Include GitHub (and portfolio if you have one) in the contact block.`,
}

func tipForCode(code string) string {
	if t, ok := tipByCode[code]; ok {
		return t
	}
	return "See docs/GUIDANCE.md in this repository for the full reference."
}