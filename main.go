package main

import (
	"os"
	"strconv"
	"strings"
)

func main() {
	// in charge only of input text and output text
	if len(os.Args) != 3 {
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, _ := os.ReadFile(inputFile)
	result := processText(string(content))

	os.WriteFile(outputFile, []byte(result), 0644)
}

func processText(text string) string {
	// build logic of each rule
	lines := strings.Split(text, "\n")
	resultLines := []string{}

	for _, line := range lines {

		words := strings.Fields(line)

		words = caseTransformation(words)
		words = numberConversion(words)
		words = articles(words)

		result := strings.Join(words, " ")
		result = punctuation(result)

		resultLines = append(resultLines, result)
	}
	return strings.Join(resultLines, "\n")

}

func caseTransformation(words []string) []string {
	// includes upper, lower and capitalize
	j := 0
	for i := 0; i < len(words); i++ {
		if j > 0 && words[i] == "(up)" {
			words[j-1] = strings.ToUpper(words[j-1])
			continue
		}
		if j > 0 && words[i] == "(low)" {
			words[j-1] = strings.ToLower(words[j-1])
			continue
		}
		if j > 0 && words[i] == "(cap)" {
			word := words[j-1]
			words[j-1] =
				strings.ToUpper(word[:1]) +
					strings.ToLower(word[1:])
			continue
		}
		if j > 0 && i+1 < len(words) && words[i] == "(up," {
			numberStr := words[i+1][:len(words[i+1])-1]
			n, _ := strconv.Atoi(numberStr)
			for k := 1; k <= n && k <= j; k++ {
				words[j-k] = strings.ToUpper(words[j-k])
			}
			i++
			continue
		}
		if j > 0 && i+1 < len(words) && words[i] == "(low," {
			numberStr := words[i+1][:len(words[i+1])-1]
			n, _ := strconv.Atoi(numberStr)
			for k := 1; k <= n && k <= j; k++ {
				words[j-k] = strings.ToLower(words[j-k])
			}
			i++
			continue
		}
		if j > 0 && i+1 < len(words) && words[i] == "(cap," {
			numberStr := words[i+1][:len(words[i+1])-1]
			n, _ := strconv.Atoi(numberStr)
			for k := 1; k <= n && k <= j; k++ {
				word := words[j-k]
				words[j-k] =
					strings.ToUpper(word[:1]) +
						strings.ToLower(word[1:])
			}
			i++
			continue
		}
		words[j] = words[i] // i is the reader and j is the writer
		j++
	}
	return words[:j]
}

func numberConversion(words []string) []string {
	// includes binary and hexadecimal versions
	j := 0

	for i := 0; i < len(words); i++ {
		if j > 0 && words[i] == "(hex)" {
			n, _ := strconv.ParseInt(words[j-1], 16, 64)
			words[j-1] = strconv.FormatInt(n, 10)
			continue
		}
		if j > 0 && words[i] == "(bin)" {
			n, _ := strconv.ParseInt(words[j-1], 2, 64)
			words[j-1] = strconv.FormatInt(n, 10)
			continue
		}
		words[j] = words[i]
		j++
	}
	return words[:j]
}

func articles(words []string) []string {
	// includes the instance transformation of 'a' depending on the starting letter of the next word
	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {
			nextWord := strings.ToLower(words[i+1])
			firstLetter := nextWord[:1]

			if firstLetter == "a" ||
				firstLetter == "e" ||
				firstLetter == "i" ||
				firstLetter == "o" ||
				firstLetter == "u" ||
				firstLetter == "h" {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return words
}

func punctuation(text string) string {
	// includes all punctuation and quotation characters
	words := strings.Fields(text)
	resultWords := []string{}
	for i := 0; i < len(words); i++ {
		if isPunctuationGroup(words[i]) {
			if len(resultWords) > 0 {
				resultWords[len(resultWords)-1] += words[i]
			}
			continue
		}
		if startsWithPunctuation(words[i]) && len(words[i]) > 1 {
			punct := words[i][:1]
			rest := words[i][1:]

			if len(resultWords) > 0 {
				resultWords[len(resultWords)-1] += punct
			}
			if rest != "" {
				resultWords = append(resultWords, rest)
			}
			continue
		}
		resultWords = append(resultWords, words[i])
	}
	result := strings.Join(resultWords, " ")
	result = formatQuotes(result)
	return result
}

func isPunctuationGroup(s string) bool {
	if s == "" {
		return false
	}
	for _, char := range s {
		if !strings.ContainsRune(".,!?;:", char) {
			return false
		}
	}
	return true
}

func formatQuotes(text string) string {
	words := strings.Fields(text)
	result := []string{}
	insideQuote := false

	for i := 0; i < len(words); i++ {
		if words[i] == "'" {
			if !insideQuote {
				insideQuote = true
				result = append(result, "'")
			} else {
				insideQuote = false
				if len(result) > 0 {
					result[len(result)-1] += "'"
				}
			}
			continue
		}
		if insideQuote && len(result) > 0 && result[len(result)-1] == "'" {
			result[len(result)-1] += words[i]
		} else {
			result = append(result, words[i])
		}
	}
	return strings.Join(result, " ")
}

func startsWithPunctuation(s string) bool {
	if s == "" {
		return false
	}
	return strings.ContainsRune(".,!?;:", rune(s[0]))
}
