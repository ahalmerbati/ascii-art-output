package functions

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func ProcessAscii(content, fontType, fileName string) {
	file := ""
	if fileName != "" {
		f, err := os.Create(fileName)
		if err != nil {
			log.Fatal("Error: could not creat output file")
		}
		defer f.Close()
		file = fileName
	}

	content = strings.ReplaceAll(content, `\r`, "")
	content = strings.ReplaceAll(content, `\n`, "\n")
	content = strings.ReplaceAll(content, `\t`, "")

	if len(content) == 0 {
		return
	}

	onlyNewlines := true
	for _, r := range content {
		if r != '\n' {
			onlyNewlines = false
			break
		}
	}

	if onlyNewlines {
		newlineCount := strings.Count(content, "\n")
		for i := 0; i < newlineCount; i++ {
			if file != "" {
				fileWriter(file, "\n")
			} else {
				fmt.Println()
			}
		}
		return
	}

	splitInput := strings.Split(content, "\n")

	for _, line := range splitInput {
		arr := []rune(line)

		if len(arr) == 0 {
			if file != "" {
				fileWriter(file, "\n")
			} else {
				fmt.Println()
			}
			continue
		}

		posStart := make([]int, 0)
		posEnd := make([]int, 0)

		for i := 0; i < len(arr); i++ {
			if arr[i] < 32 || arr[i] > 126 {
				log.Fatal("Error: Invalid characters entered in the argument.")
			}
			posStart = append(posStart, ((int(arr[i])-32)*9)+1)
			posEnd = append(posEnd, posStart[i]+8)
		}

		allChars := make([][]string, len(arr))
		for i := 0; i < len(posStart); i++ {
			allChars[i] = FileOpener(fontType+".txt", posStart[i], posEnd[i])
		}

		for row := 0; row < 8; row++ {
			for _, charArt := range allChars {
				if file != "" {
					fileWriter(file, charArt[row])
				} else {
					fmt.Print(charArt[row])
				}

			}
			if file != "" {
				fileWriter(file, "\n")
			} else {
				fmt.Println()
			}
		}
	}
}
