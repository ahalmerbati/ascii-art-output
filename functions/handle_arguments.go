package functions

import (
	"log"
	"strings"
)

func HandleArgs(args []string) {
	if len(args) > 3 || len(args) < 1 {
		log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	}

	fontType := "standard"

	if len(args) == 2 {
		fontType = strings.ToLower(args[1])
		if !(fontType == "standard" || fontType == "thinkertoy" || fontType == "shadow") {
			log.Fatal("\n\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
		}
	}

	ProcessAscii(args[0], args[1], args[2])
}
