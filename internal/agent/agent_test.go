package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tmc/langchaingo/llms"
)

func TestGetTools(t *testing.T) {
	tools := GetTools()

	assert.Len(t, tools, 1)
	assert.Equal(t, "grep", tools[0].Function.Name)
	assert.Equal(t, "function", tools[0].Type)
	assert.NotEmpty(t, tools[0].Function.Description)
}

func TestGrepToolDefinition(t *testing.T) {
	tool := GrepTool

	assert.Equal(t, "grep", tool.Function.Name)
	assert.Equal(t, "function", tool.Type)

	params := tool.Function.Parameters
	assert.NotNil(t, params)

	paramMap, ok := params.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "object", paramMap["type"])

	props, ok := paramMap["properties"].(map[string]any)
	assert.True(t, ok)
	assert.Contains(t, props, "pattern")
	assert.Contains(t, props, "path")

	required, ok := paramMap["required"].([]string)
	assert.True(t, ok)
	assert.Contains(t, required, "pattern")
}

func TestExecuteTool_UnknownTool(t *testing.T) {
	result, err := ExecuteTool("unknown_tool", "{}", nil)

	assert.Error(t, err)
	assert.Empty(t, result)
	assert.Contains(t, err.Error(), "unknown tool")
}

func TestExecuteTool_GrepWithInvalidJSON(t *testing.T) {
	result, err := ExecuteTool("grep", "invalid json", nil)

	assert.Error(t, err)
	assert.Empty(t, result)
	assert.Contains(t, err.Error(), "failed to parse")
}

func TestExecuteTool_GrepWithMissingPattern(t *testing.T) {
	result, err := ExecuteTool("grep", `{"path": "."}`, nil)

	assert.Error(t, err)
	assert.Empty(t, result)
	assert.Contains(t, err.Error(), "pattern is required")
}

func TestExecuteTool_GrepSuccess(t *testing.T) {
	result, err := ExecuteTool("grep", `{"pattern": "func", "path": "."}`, nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "result")
}

func TestBuildSystemPrompt(t *testing.T) {
	prompt := buildSystemPrompt("Test instruction")

	assert.Contains(t, prompt, "Test instruction")
	assert.Contains(t, prompt, "<system>")
	assert.Contains(t, prompt, "grep tool")
}

func TestApplyDefaults(t *testing.T) {
	cfg := Config{}
	cfg = applyDefaults(cfg)

	assert.Equal(t, "code_agent", cfg.Name)
	assert.NotEmpty(t, cfg.Description)
	assert.NotEmpty(t, cfg.Instruction)
	assert.NotNil(t, cfg.Logger)
}

func TestApplyDefaults_PreservesExistingValues(t *testing.T) {
	cfg := Config{
		Name:        "custom_name",
		Description: "custom description",
		Instruction: "custom instruction",
	}
	cfg = applyDefaults(cfg)

	assert.Equal(t, "custom_name", cfg.Name)
	assert.Equal(t, "custom description", cfg.Description)
	assert.Equal(t, "custom instruction", cfg.Instruction)
}

func TestBuildGrepArgs(t *testing.T) {
	input := &GrepInput{
		Pattern:       "test",
		Path:          "/tmp",
		ExcludedFiles: []string{"*.log"},
		ExcludedDirs:  []string{"vendor"},
	}

	args := buildGrepArgs(input)

	assert.Contains(t, args, "-r")
	assert.Contains(t, args, "-n")
	assert.Contains(t, args, "-H")
	assert.Contains(t, args, "test")
	assert.Contains(t, args, "/tmp")
	assert.Contains(t, args, "--exclude=*.log")
	assert.Contains(t, args, "--exclude-dir=vendor")
}

func TestBuildRipgrepArgs(t *testing.T) {
	input := &GrepInput{
		Pattern:       "test",
		Path:          "/tmp",
		ExcludedFiles: []string{"*.log"},
		ExcludedDirs:  []string{"vendor"},
	}

	args := buildRipgrepArgs(input)

	assert.Contains(t, args, "-n")
	assert.Contains(t, args, "test")
	assert.Contains(t, args, "/tmp")
	assert.Contains(t, args, "-g")
	assert.Contains(t, args, "!*.log")
	assert.Contains(t, args, "!vendor")
}

func TestShouldUseRipgrep_NoExclusions(t *testing.T) {
	input := &GrepInput{
		Pattern: "test",
		Path:    ".",
	}

	result := shouldUseRipgrep(input)
	assert.False(t, result)
}

func TestAgent_BuildInitialMessages(t *testing.T) {
	a := &Agent{
		instruction: "test instruction",
	}

	messages := a.buildInitialMessages("test query")

	assert.Len(t, messages, 2)
	assert.Equal(t, llms.ChatMessageTypeSystem, messages[0].Role)
	assert.Equal(t, llms.ChatMessageTypeHuman, messages[1].Role)
}

func TestNew_MissingAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	agent, err := New(Config{})

	assert.Error(t, err)
	assert.Nil(t, agent)
	assert.Contains(t, err.Error(), "ANTHROPIC_API_KEY")
}
