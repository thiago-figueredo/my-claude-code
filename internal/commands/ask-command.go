package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"thiago-figueredo/my-claude-code/internal/agent"
	"thiago-figueredo/my-claude-code/pkg/logger"

	"github.com/google/subcommands"
	"github.com/joho/godotenv"
)

type EnvLoader func(filenames ...string) error

type AskCommand struct {
	EnvLoader EnvLoader
	Logger    logger.Logger
	ModelID   string
}

func (c *AskCommand) Name() string {
	return "ask"
}

func (c *AskCommand) Synopsis() string {
	return "ask LLM a question"
}

func (c *AskCommand) Usage() string {
	return `
    Ask AI a question

    Usage:
    ask <question>

    Examples:
    ask "What are the most common patterns in the codebase?"
	`
}

func (c *AskCommand) SetFlags(f *flag.FlagSet) {}

func (c *AskCommand) Execute(
	ctx context.Context,
	f *flag.FlagSet,
	_ ...any,
) subcommands.ExitStatus {
	query := f.Arg(0)

	if len(strings.TrimSpace(query)) == 0 {
		c.Logger.Error("Query must not be empty")
		return subcommands.ExitFailure
	}

	envLoader := c.envLoader()

	err := envLoader(".env")
	if err != nil {
		c.Logger.Error("Failed to load .env file: %v", err)
	}

	agentInstance, err := agent.New(agent.Config{
		Name:        "code_search_agent",
		Description: "Searches and analyzes code using grep",
		Instruction: c.instruction(),
		ModelID:     c.ModelID,
		Logger:      c.Logger,
	})

	if err != nil {
		c.Logger.Error("Failed to create agent: %v", err)
		fmt.Printf("Error: %v\n", err)
		return subcommands.ExitFailure
	}

	err = agentInstance.Run(ctx, query)
	if err != nil {
		c.Logger.Error("Agent execution failed: %v", err)
		fmt.Printf("Error: %v\n", err)
		return subcommands.ExitFailure
	}

	return subcommands.ExitSuccess
}

func (c *AskCommand) envLoader() EnvLoader {
	if c.EnvLoader != nil {
		return c.EnvLoader
	}

	return godotenv.Load
}

func (c *AskCommand) instruction() string {
	return `
	You are a code search specialist. When asked to find patterns, code, or text in files, always use the grep tool.
	Analyze the results and provide helpful summaries.",
	`
}