package analysis

var actionVerbs = []string{
	"achieved", "analyzed", "built", "communicated", "created", "designed", "developed",
	"executed", "helped", "improved", "increased", "led", "managed", "monitored",
	"organized", "reduced", "researched", "resolved", "tested", "worked on",
}

var actionSynonyms = map[string][]string{
	"developed":    {"engineered", "implemented", "programmed", "designed", "created"},
	"built":        {"assembled", "constructed", "established", "produced", "devised"},
	"created":      {"innovated", "initiated", "authored", "originated", "designed"},
	"designed":     {"conceptualized", "crafted", "modeled", "planned", "drafted"},
	"led":          {"directed", "oversaw", "coordinated", "supervised", "mentored"},
	"managed":      {"orchestrated", "guided", "administered", "facilitated", "delegated"},
	"worked on":    {"collaborated on", "contributed to", "participated in", "executed", "supported"},
	"helped":       {"assisted", "aided", "advised", "mentored", "supported"},
	"communicated": {"presented", "articulated", "conveyed", "documented", "reported"},
	"researched":   {"investigated", "explored", "examined", "studied", "analyzed"},
	"analyzed":     {"assessed", "evaluated", "interpreted", "measured", "reviewed"},
	"tested":       {"validated", "verified", "benchmarked", "debugged", "inspected"},
	"improved":     {"optimized", "refined", "enhanced", "streamlined", "modernized"},
	"achieved":     {"accomplished", "delivered", "attained", "completed", "secured"},
	"increased":    {"boosted", "expanded", "elevated", "amplified", "augmented"},
	"reduced":      {"decreased", "cut", "minimized", "streamlined", "eliminated"},
	"organized":    {"arranged", "structured", "scheduled", "systematized", "prioritized"},
	"executed":     {"implemented", "performed", "carried out", "fulfilled", "realized"},
	"monitored":    {"tracked", "observed", "supervised", "evaluated", "checked"},
	"resolved":     {"fixed", "solved", "rectified", "addressed", "handled"},
}

func synonymsFor(verb string) []string {
	return actionSynonyms[verb]
}

// Power verbs suggested at bullet lines.
var completionVerbs = []string{
	"Achieved", "Built", "Delivered", "Developed", "Engineered", "Implemented",
	"Increased", "Led", "Managed", "Optimized", "Reduced", "Scaled", "Spearheaded",
	"Streamlined",
}