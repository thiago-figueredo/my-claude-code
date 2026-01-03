package commands

import (
	"context"
	"flag"
	"testing"

	"thiago-figueredo/my-claude-code/pkg/logger"

	"github.com/google/subcommands"
	"github.com/stretchr/testify/assert"
)

type mockLogger struct{}

func (m *mockLogger) Info(template string, args ...interface{})  {}
func (m *mockLogger) Error(template string, args ...interface{}) {}
func (m *mockLogger) Abort(template string, args ...interface{}) {}

func TestAskCommand_Name(t *testing.T) {
	cmd := &AskCommand{}
	assert.Equal(t, "ask", cmd.Name())
}

func TestAskCommand_Synopsis(t *testing.T) {
	cmd := &AskCommand{}
	assert.NotEmpty(t, cmd.Synopsis())
}

func TestAskCommand_Usage(t *testing.T) {
	cmd := &AskCommand{}
	assert.NotEmpty(t, cmd.Usage())
	assert.Contains(t, cmd.Usage(), "ask")
}

func TestAskCommand_Execute_EmptyQuery(t *testing.T) {
	cmd := &AskCommand{
		Logger: &mockLogger{},
	}

	f := flag.NewFlagSet("test", flag.ContinueOnError)

	status := cmd.Execute(context.Background(), f)

	assert.Equal(t, subcommands.ExitFailure, status)
}

func TestAskCommand_Execute_MissingAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	cmd := &AskCommand{
		Logger:    &mockLogger{},
		ModelID:   "claude-3-haiku",
		EnvLoader: func(filenames ...string) error { return nil },
	}

	f := flag.NewFlagSet("test", flag.ContinueOnError)
	f.Parse([]string{"test query"})

	status := cmd.Execute(context.Background(), f)

	assert.Equal(t, subcommands.ExitFailure, status)
}

func TestAskCommand_EnvLoader_Default(t *testing.T) {
	cmd := &AskCommand{
		Logger: logger.DefaultFileLogger,
	}

	loader := cmd.envLoader()
	assert.NotNil(t, loader)
}

func TestAskCommand_EnvLoader_Custom(t *testing.T) {
	called := false
	customLoader := func(filenames ...string) error {
		called = true
		return nil
	}

	cmd := &AskCommand{
		EnvLoader: customLoader,
	}

	loader := cmd.envLoader()
	loader()

	assert.True(t, called)
}
