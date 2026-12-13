# Resume & ATS guidance (built-in)

This project ships its own optimization rules in the LSP. Use diagnostics, hovers, and code actions in the editor; this document is the longer reference.

## Bullet quality (X–Y–Z)

Structure: **Accomplished [X] as measured by [Y] by doing [Z].**

- **X** — outcome  
- **Y** — metric or scale  
- **Z** — how you did it  

Example: *Increased deployment frequency by 3× (weekly → daily) by introducing automated release checks.*

Avoid duty language: “responsible for”, “helped with”, “worked on”. Lead with a strong verb and a result.

## Quantification

When you can, add at least one of:

| Type | Examples |
|------|----------|
| Money | revenue, savings, budget |
| Time | cycle time, latency, time-to-market |
| Percent | growth, error reduction, SLA |
| Volume | users, tickets/day, team size |
| Quality | satisfaction score, accuracy |

If exact numbers are unknown, use defensible estimates or ranges and be ready to explain them in an interview.

## ATS-friendly plain text

- Single column; simple bullets (`-`, `*`, `•`)  
- Standard section titles: **Work Experience**, **Education**, **Skills**, **Summary**  
- Contact info in the body (not only in headers/footers)  
- Avoid: tables, multi-column layouts, emoji, skill bars, text in images  
- Prefer `.docx` or text-based `.pdf` when exporting for applications  

## Technical resumes

- List **Skills** with concrete tools and languages (ATS keyword matching)  
- Include **GitHub** (and portfolio if you have one) near contact info  
- Bullets should pair **technical work** with **business impact** (scale, reliability, cost)  

## Action verbs

Vary verbs across bullets. If the same word appears three or more times, rephrase or pick a synonym so each line highlights a different strength.

## Diagnostic codes

| Code | Meaning |
|------|---------|
| `resume/no-metrics` | Bullet lacks measurable impact |
| `resume/weak-phrase` | Duty-focused or vague wording |
| `resume/passive-voice` | Passive framing |
| `resume/cliche` | Overused buzzphrase |
| `resume/overused-verb` | Same verb repeated too often |
| `resume/ats-format` | Layout/parsing risk in plain text |
| `resume/section-header` | Non-standard section title |
| `resume/bullet-length` | Hard to scan in one glance |
| `resume/missing-tech-link` | Tech skills present, no GitHub line |