package ascii

import (
	"fmt"
	"os"
	"strings"
)

func PrintArt(input, style string) string {
	fontDir := "fonts/"
	style = fontDir + style + ".txt"
	font, err := os.ReadFile(style)
	if err != nil {
		return ""
	}
	fontStr := string(font)
	lines := strings.Split(fontStr, "\n")
	for i, linesi := range lines {
		lines[i] = strings.Replace(linesi, "\r", "", -1)
	}

	horizontalLines := make([]string, 8)

	for _, letter := range input {
		if int(letter) < 32 || int(letter) > 126 {
			fmt.Println("Error: Invalid character")
			os.Exit(0)
		} else {
			lineNum := ((int(letter) - 32) * 9) + 2
			startLine := lineNum - 1
			endLine := lineNum + 6
			for i := startLine; i <= endLine; i++ {
				if i >= 0 && i < len(lines) {
					horizontalLines[i-startLine] += lines[i]
				}
			}
		}
	}

	output := strings.Join(horizontalLines, "\n") + "\n"
	return output
}
