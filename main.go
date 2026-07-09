package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("sample.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(data)
	result := text

	result = HexTodecimal(result)
	result = BinTodecimal(result)
	result = Capitalize(result)
	result = ToUpper(result)
	result = ToLower(result)
	result = nextword(result)
	result = Punctuation(result)
	result = Fixquotes(result)
	result = FixAandAn(result)

	err = os.WriteFile("result.txt", []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
	fmt.Println("Executed! Check result.txt")
}