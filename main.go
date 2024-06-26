package main

import (
	ascii "ascii/funcs" // Adjust the import path to where your funcs package is located
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

func main() {
	var (
		align string
		input string
	)
	// alignment := "left"

	flag.StringVar(&align, "align", "left", "Alignment (center, left, right, justify)")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER] Example: go run . --align=right something")
		os.Exit(1)
	}

	input = args[0]
	banner := "standard"
	if len(args) > 1 {
		banner = args[1]
		if !ascii.IsBannerValid(banner) {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER] Example: go run . --align=right something shadow")
			os.Exit(1)
		}
	}

	if len(args) > 2 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		fmt.Println("Example: go run . --align=right something shadow")
		os.Exit(1)
	}

	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		fmt.Println("Error getting terminal size:", err)
		os.Exit(1)
	}

	if align == "justify" {
		input = SpacesCleaner(input)
	}

	fmt.Printf("input: %v\n", input)

	art := ascii.PrintArt(input, banner)
	artLines := ascii.SplitIntoLines(art) // Ensure you have a function to split text into lines
	artWidth := ascii.CalculateASCIISpaceUsage(artLines)
	fmt.Printf("The ASCII art uses %d out of %d columns.\n", artWidth, width)

	var result string
	switch align {
	case "center":
		result = ascii.AlignCenter(art, width)
	case "left":
		result = ascii.AlignLeft(art)
	case "right":
		result = ascii.AlignRight(art, width)
	case "justify":
		result = ascii.AlignJustify(artWidth, input, width, banner)
	default:
		fmt.Println("Invalid alignment option. Use 'center', 'left', 'right', or 'justify'.")
		os.Exit(1)
	}

	fmt.Print(result)
}

func SpacesCleaner(str string) string {
	str = strings.TrimSpace(str)

	arr := strings.Split(str, " ")
	temp := []string{}

	for i := 0; i < len(arr); i++ {
		if len(arr[i]) != 0 {
			temp = append(temp, arr[i])
		}
	}
	return strings.Join(temp, " ")
}
