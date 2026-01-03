package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"thiago-figueredo/my-claude-code/pkg/logger"

	"github.com/tmc/langchaingo/llms"
)

type GrepInput struct {
	Pattern       string   `json:"pattern"`
	Path          string   `json:"path,omitempty"`
	ExcludedFiles []string `json:"excluded_files,omitempty"`
	ExcludedDirs  []string `json:"excluded_dirs,omitempty"`
}

type GrepOutput struct {
	Result  string `json:"result"`
	IsError bool   `json:"is_error"`
}

var GrepTool = llms.Tool{
	Type: "function",
	Function: &llms.FunctionDefinition{
		Name:        "grep",
		Description: "Search for a pattern in the codebase using grep/ripgrep. Returns file paths, line numbers, and matching lines. Supports exclusions when ripgrep is available.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"pattern": map[string]any{
					"type":        "string",
					"description": "The pattern to search for (regex supported)",
				},
				"path": map[string]any{
					"type":        "string",
					"description": "The directory path to search in. Defaults to current directory.",
				},
				"excluded_files": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "File patterns to exclude from search",
				},
				"excluded_dirs": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Directory patterns to exclude from search",
				},
			},
			"required": []string{"pattern"},
		},
	},
}

func Execute(functionCall llms.ToolCall, log logger.Logger) (string, error) {
	toolName := functionCall.FunctionCall.Name
	toolArgs := functionCall.FunctionCall.Arguments

	switch toolName {
	case "grep":
		return executeGrep(toolArgs, log)
	default:
		return "", fmt.Errorf("unknown tool: %s", toolName)
	}
}

func executeGrep(argsJSON string, log logger.Logger) (string, error) {
	if log == nil {
		log = logger.DefaultFileLogger
	}

	var input GrepInput
	if err := json.Unmarshal([]byte(argsJSON), &input); err != nil {
		return "", fmt.Errorf("failed to parse grep arguments: %w", err)
	}

	if input.Pattern == "" {
		return "", fmt.Errorf("pattern is required")
	}

	if input.Path == "" {
		input.Path = "."
	}

	command := "grep"
	var args []string

	if shouldUseRipgrep(&input) {
		command = "rg"
		args = buildRipgrepArgs(&input)
	} else {
		args = buildGrepArgs(&input)
	}

	log.Info("Running `%s %s`", command, strings.Join(args, " "))

	result, err := runCommand(command, args...)
	if err != nil {
		return "", err
	}

	if result == "" {
		result = "No matches found"
	}

	output := GrepOutput{Result: result, IsError: false}
	outputJSON, _ := json.MarshalIndent(output, "", "  ")

	return string(outputJSON), nil
}

func buildGrepArgs(input *GrepInput) []string {
	args := []string{"-r", "-n", "-H", input.Pattern, input.Path}

	for _, pattern := range input.ExcludedFiles {
		args = append(args, "--exclude="+pattern)
	}

	for _, pattern := range input.ExcludedDirs {
		args = append(args, "--exclude-dir="+pattern)
	}

	return args
}

func buildRipgrepArgs(input *GrepInput) []string {
	args := []string{"-n", input.Pattern, input.Path}

	for _, pattern := range input.ExcludedFiles {
		args = append(args, "-g", "!"+pattern)
	}

	for _, pattern := range input.ExcludedDirs {
		args = append(args, "-g", "!"+pattern)
	}

	return args
}

func shouldUseRipgrep(input *GrepInput) bool {
	if len(input.ExcludedFiles) == 0 && len(input.ExcludedDirs) == 0 {
		return false
	}

	if _, err := exec.LookPath("rg"); err != nil {
		return false
	}

	return true
}

func runCommand(command string, args ...string) (string, error) {
	cmd := exec.Command(command, args...)

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()

	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
		return "No matches found", nil
	}

	if err != nil {
		return "", fmt.Errorf("%s failed: %v - %s", command, err, stderr.String())
	}

	return strings.TrimSpace(out.String()), nil
}
