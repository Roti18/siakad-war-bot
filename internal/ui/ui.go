package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ANSI Escape Codes
const (
	Reset        = "\033[0m"
	Bold         = "\033[1m"
	Dim          = "\033[2m"
	Black        = "\033[30m"
	Red          = "\033[31m"
	Green        = "\033[32m"
	Yellow       = "\033[33m"
	Blue         = "\033[34m"
	Magenta      = "\033[35m"
	Cyan         = "\033[36m"
	White        = "\033[37m"
	Gray         = "\033[90m"
	LightRed     = "\033[91m"
	LightGreen   = "\033[92m"
	LightYellow  = "\033[93m"
	LightBlue    = "\033[94m"
	LightMagenta = "\033[95m"
	LightCyan    = "\033[96m"
)

func Header(title string) {
	fmt.Printf("\n%s%s[=== %s ===]%s\n", Bold, LightCyan, title, Reset)
}

func Footer() {
	// Spacing minimalis
}

func Step(status, msg string) {
	fmt.Printf("[%s] %s\n", status, msg)
}

func BulletPoint(label, value string) {
	if strings.HasPrefix(label, "[") && strings.HasSuffix(label, "]") {
		fmt.Printf("  • %s%s%s %s\n", Bold, label, Reset, value)
	} else {
		fmt.Printf("  • %s%s%s: %s%s%s\n", Bold, label, Reset, LightGreen, value, Reset)
	}
}

func LogSuccess(msg string) {
	fmt.Printf("%s[SUCCESS]%s %s\n", LightGreen, Reset, msg)
}

func LogError(msg string) {
	fmt.Printf("%s[ERROR]%s   %s\n", LightRed, Reset, msg)
}

func LogWarning(msg string) {
	fmt.Printf("%s[WARN]%s    %s\n", LightYellow, Reset, msg)
}

func LogInfo(msg string) {
	fmt.Printf("%s[INFO]%s    %s\n", LightCyan, Reset, msg)
}

// Structured War Attempt tree formatters
func LogWarHeader(attempt int, targetCount int) {
	fmt.Printf("\n%s%s[WAR #%d]%s %sPercobaan Ke-%d%s %s(Target: %d matkul)%s\n", Bold, LightCyan, attempt, Reset, Bold, attempt, Reset, Gray, targetCount, Reset)
}

func LogBranch(tag, msg string, isLast bool) {
	branch := "├──"
	if isLast {
		branch = "└──"
	}
	fmt.Printf("  %s%s%s %s[%s]%s %s\n", Gray, branch, Reset, Bold, tag, Reset, msg)
}

func LogSubBranch(tag, msg string, isLast bool) {
	branch := "├──"
	if isLast {
		branch = "└──"
	}
	fmt.Printf("  │   %s%s%s %s[%s]%s %s\n", Gray, branch, Reset, Bold, tag, Reset, msg)
}

func Prompt(label string, defaultValue string) string {
	reader := bufio.NewReader(os.Stdin)
	if defaultValue != "" {
		fmt.Printf("%s[INPUT]%s %s %s(%s)%s: ", LightMagenta, Reset, label, Gray, defaultValue, Reset)
	} else {
		fmt.Printf("%s[INPUT]%s %s: ", LightMagenta, Reset, label)
	}
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}
	return input
}

func PromptRequired(label string) string {
	for {
		val := Prompt(label, "")
		if val != "" {
			return val
		}
		LogWarning("Input tidak boleh kosong!")
	}
}

func PromptConfirm(label string, defaultYes bool) bool {
	choices := "Y/n"
	if !defaultYes {
		choices = "y/N"
	}
	val := Prompt(fmt.Sprintf("%s [%s]", label, choices), "")
	val = strings.ToLower(strings.TrimSpace(val))
	if val == "" {
		return defaultYes
	}
	return val == "y" || val == "yes"
}
