package ascii

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func AlignLeft(text string) string {
	return text
}

func AlignCenter(text string, terminalWidth int) string {
	lines := strings.Split(text, "\n")
	centered := ""
	for _, line := range lines {
		spaces := strings.Repeat(" ", (terminalWidth-len(line))/2)
		centered += spaces + line + "\n"
	}
	return centered
}

func AlignRight(text string, terminalWidth int) string {
	lines := strings.Split(text, "\n")
	rightAligned := ""
	for _, line := range lines {
		spaces := strings.Repeat(" ", terminalWidth-len(line))
		rightAligned += spaces + line + "\n"
	}
	return rightAligned
}

func AlignJustify(artWidth int, input string, terminalWidth int, banner string) string {
	// lines := strings.Split(text, "\n")
	num := (terminalWidth - artWidth) / (6 * CountSpaces(input))

	fmt.Println("the input is", input)
	fmt.Println("the output is", AddSpaces(input, num))

	art := PrintArt(AddSpaces(input, num), banner)

	artLines := SplitIntoLines(art) // Ensure you have a function to split text into lines
	newartWidth := CalculateASCIISpaceUsage(artLines)
	fmt.Printf("The ASCII art uses %d out of %d columns.\n", newartWidth, terminalWidth)

	if len(artLines[0]) > terminalWidth {
		log.Println("your ascii art is bigger then the terminal")
		os.Exit(0)

	}

	// for _, line := range lines {
	// 	lineLength := len(line) // Calculate the actual length of the line
	// 	if lineLength <= 1 {
	// 		justified += "\n" // Handle empty lines by simply appending a newline
	// 		continue
	// 	}

	// 	// If the line is shorter than the terminal width, apply padding
	// 	if lineLength < terminalWidth {
	// 		paddingLength := (terminalWidth - CalculateASCIISpaceUsage(lines)) / 12
	// 		padding := strings.Repeat(" ", paddingLength)
	// 		extraSpace := "" // Extra space for odd length differences
	// 		fmt.Println(padding)
	// 		if (terminalWidth-lineLength)%2 != 0 {
	// 			extraSpace = " " // Add an extra space to the right if the difference is odd
	// 		}

	// 		justified += padding + line + padding + extraSpace + "\n"
	// 	} else {
	// 		// If line length is equal to or greater than terminal width, use as is
	// 		justified += line + "\n"
	// 	}
	// }

	return art
}

func AddSpaces(str string, num int) string {
	add := num

	fmt.Printf("add: %v\n", add)

	temp := ""
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			temp += string(str[i])
		} else {
			for i := 0; i <= add; i++ {
				temp += " "
			}
		}
	}

	return temp
}

func CountSpaces(str string) int {
	num := 0
	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			num++
		}
	}
	return num
}
