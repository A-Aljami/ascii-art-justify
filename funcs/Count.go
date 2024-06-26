package ascii

import (
	"strings"
	"unicode/utf8"
)

// CalculateASCIISpaceUsage calculates the maximum width of ASCII art lines.
func CalculateASCIISpaceUsage(lines []string) (maxWidth int) {
	for _, line := range lines {
		// Calculate the length of the line in terms of visual characters.
		lineWidth := utf8.RuneCountInString(line)
		if lineWidth > maxWidth {
			maxWidth = lineWidth // Update maxWidth if this line is longer.
		}
	}
	return maxWidth
}

func SplitIntoLines(text string) []string {
	return strings.Split(text, "\n") // Splits the text at every newline character.
}
