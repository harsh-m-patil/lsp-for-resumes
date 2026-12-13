package analysis

import "github.com/harsh-m-patil/ats-optimus-prime-lsp/lsp"

func LineRange(line, start, end int) lsp.Range {
	return lsp.Range{
		Start: lsp.Position{Line: line, Character: start},
		End:   lsp.Position{Line: line, Character: end},
	}
}

func indexToUTF16Offset(line string, byteIdx int) int {
	if byteIdx <= 0 {
		return 0
	}
	if byteIdx >= len(line) {
		return len([]rune(line))
	}
	return len([]rune(line[:byteIdx]))
}

func subrangeOnLine(lineNum int, line, match string, byteStart int) lsp.Range {
	start := indexToUTF16Offset(line, byteStart)
	end := indexToUTF16Offset(line, byteStart+len(match))
	return LineRange(lineNum, start, end)
}