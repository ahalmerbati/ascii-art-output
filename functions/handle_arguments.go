package functions

import (
	"log"
	"strings"
)

func HandleArgs(args []string) {
	if len(args) > 3 || len(args) < 1 {
		log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	}

	var outputFile string
	var text string
	fontType := "standard"

	if strings.HasPrefix(args[0], "--output=") && strings.Index(args[0], "--output=") == 0 {
		outputFile = strings.TrimPrefix(args[0], "--output=")

		if !strings.HasSuffix(outputFile, ".txt") {
			outputFile += ".txt"
		}

		if len(args) < 2 || len(args) > 3 {
			log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
		}

		text = args[1]

		if len(args) == 3 {
			fontType = strings.ToLower(args[2])
		}
		if !(fontType == "standard" || fontType == "thinkertoy" || fontType == "shadow") {
			log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
		}
	} else {
		if len(args) > 2 {
			log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
		}
		text = args[0]

		if len(args) == 2 {
			fontType = strings.ToLower(args[1])
		}
	}

	if !(fontType == "standard" || fontType == "thinkertoy" || fontType == "shadow") {
		log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	}

	if strings.ToLower(outputFile) == "standard.txt" || strings.ToLower(outputFile) == "shadow.txt" || strings.ToLower(outputFile) == "thinkertoy.txt" {
		log.Fatal("Error: cannot overwrite font files")
	}

	ProcessAscii(text, fontType, outputFile)
}
