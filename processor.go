package main

import (
	"regexp"
	"strconv"
	"strings"
)

func HexTodecimal(hex string) string {
	words := ""
	word := strings.Fields(hex)
	for i := 0; i < len(word); i++ {
		if word[i] == "(hex)" && i > 0 {
			decimal, _ := strconv.ParseInt(word[i-1], 16, 64)
			word[i-1] = strconv.FormatInt(decimal, 10)
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(hex)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func BinTodecimal(bin string) string {
	words := ""
	word := strings.Fields(bin)
	for i := 0; i < len(word); i++ {
		if word[i] == "(bin)" && i > 0 {
			decimal, _ := strconv.ParseInt(word[i-1], 2, 64)
			word[i-1] = strconv.FormatInt(decimal, 10)
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(bin)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func Capitalize(s string) string {
	words := ""
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(cap)" && i > 0 {
			word[i-1] = strings.Title(word[i-1])
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(cap)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func ToUpper(s string) string {
	words := ""
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(up)" && i > 0 {
			word[i-1] = strings.ToUpper(word[i-1])
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(up)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func ToLower(s string) string {
	words := ""
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(low)" && i > 0 {
			word[i-1] = strings.ToLower(word[i-1])
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(low)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func nextword(text string) string {
	word := strings.Fields(text)
	result := []string{}
	for i := 0; i < len(word); i++ {
		if word[i] == "(cap," {
			if len(result) > 0 {
				trim := strings.TrimSuffix(word[i+1], ")")
				num, _ := strconv.Atoi(trim)
				if num > len(result) {
					num = len(result)
				}
				for j := len(result) - num; j < len(result); j++ {
					result[j] = strings.Title(result[j])
				}
			}
			i++
			continue
		}
		if word[i] == "(low," {
			if len(result) > 0 {
				trim := strings.TrimSuffix(word[i+1], ")")
				num, _ := strconv.Atoi(trim)
				if num > len(result) {
					num = len(result)
				}
				for j := len(result) - num; j < len(result); j++ {
					result[j] = strings.ToLower(result[j])
				}
			}
			i++
			continue
		}
		if word[i] == "(up," {
			if len(result) > 0 {
				trim := strings.TrimSuffix(word[i+1], ")")
				num, _ := strconv.Atoi(trim)
				if num > len(result) {
					num = len(result)
				}
				for j := len(result) - num; j < len(result); j++ {
					result[j] = strings.ToUpper(result[j])
				}
			}
			i++
			continue
		}
		result = append(result, word[i])
	}
	return strings.Join(result, " ")
}

func Punctuation(s string) string {
	reRemoveSpace := regexp.MustCompile(`\s+([.,!?;:])`)
	reAddSpace := regexp.MustCompile(`([.,!?;:])([^\s.,!?;:])`)

	s = reRemoveSpace.ReplaceAllString(s, "$1")
	s = reAddSpace.ReplaceAllString(s, "$1 $2")
	
	return s
}

func Fixquotes(s string) string {
	re1 := regexp.MustCompile(`'\s+(.*?)\s+'`)
	s = re1.ReplaceAllString(s, "'$1'")

	re2 := regexp.MustCompile(`"\s+(.*?)\s+"`)
	s = re2.ReplaceAllString(s, "\"$1\"")

	text := strings.Fields(s)
	return strings.Join(text, " ")
}

func FixAandAn(s string) string {
    re := regexp.MustCompile(`\b([Aa])\s+([aeiouhAEIOUH]\w*)`)
    return re.ReplaceAllStringFunc(s, func(s string) string {
        articles := strings.Fields(s)

        if articles[0] == "A" {
            return "An " + articles[1]
        }
        return "an " + articles[1]
    })
}