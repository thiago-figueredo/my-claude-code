package agent

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"thiago-figueredo/my-claude-code/internal/agent/tools"
	"thiago-figueredo/my-claude-code/pkg/logger"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
)

type Config struct {
	Name        string
	Description string
	Instruction string
	ModelID     string
	Logger      logger.Logger
}

type Agent struct {
	startTime   time.Time
	name        string
	description string
	instruction string
	llm         llms.Model
	tools       []llms.Tool
	logger      logger.Logger
}

func New(cfg Config) (*Agent, error) {
	cfg = applyDefaults(cfg)

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY is required")
	}

	llm, err := anthropic.New(
		anthropic.WithModel(cfg.ModelID),
		anthropic.WithToken(apiKey),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Anthropic LLM: %w", err)
	}

	cfg.Logger.Info("Loaded model: %s", cfg.ModelID)

	return &Agent{
		name:        cfg.Name,
		description: cfg.Description,
		instruction: cfg.Instruction,
		llm:         llm,
		tools:       tools.GetAll(),
		logger:      cfg.Logger,
		startTime:   time.Now(),
	}, nil
}

func applyDefaults(cfg Config) Config {
	if cfg.Name == "" {
		cfg.Name = "code_agent"
	}
	if cfg.Description == "" {
		cfg.Description = "A code assistant agent"
	}
	if cfg.Instruction == "" {
		cfg.Instruction = "You are a helpful code assistant. When asked to search for patterns, code, or text in files, use the grep tool."
	}
	if cfg.Logger == nil {
		cfg.Logger = logger.DefaultFileLogger
	}
	return cfg
}

func (a *Agent) Run(ctx context.Context, query string) error {
	a.logger.Info("Running agent with query: `%s`", query)

	messageHistory := a.buildInitialMessages(query)

	return a.runLoop(ctx, messageHistory)
}

func (a *Agent) buildInitialMessages(query string) []llms.MessageContent {
	return []llms.MessageContent{
		{
			Role:  llms.ChatMessageTypeSystem,
			Parts: []llms.ContentPart{llms.TextContent{Text: buildSystemPrompt(a.instruction)}},
		},
		{
			Role:  llms.ChatMessageTypeHuman,
			Parts: []llms.ContentPart{llms.TextContent{Text: query}},
		},
	}
}

func (a *Agent) runLoop(ctx context.Context, messages []llms.MessageContent) error {
	for {
		a.logger.Info("Calling LLM with %d messages", len(messages))
		a.logger.Info("Messages: %s", messages)

		resp, err := a.llm.GenerateContent(ctx, messages, llms.WithTools(a.tools))
		if err != nil {
			return fmt.Errorf("LLM call failed: %w", err)
		}

		a.logger.Info("Received response with %d choices", len(resp.Choices))

		if len(resp.Choices) == 0 {
			return fmt.Errorf("empty response from LLM")
		}

		a.logger.Info("Processing choices: %s", resp.Choices)

		var hasToolCalls bool

		hasToolCalls, messages = a.processChoices(resp.Choices, messages)

		if !hasToolCalls {
			break
		}
	}

	a.logger.Info("Agent execution completed in %s", time.Since(a.startTime))
	fmt.Printf("Agent execution completed in %s\n", time.Since(a.startTime))

	return nil
}

func (a *Agent) processChoices(choices []*llms.ContentChoice, messages []llms.MessageContent) (bool, []llms.MessageContent) {
	var hasToolCalls = false
	var totalToolCalls int
	wg := sync.WaitGroup{}

	for _, choice := range choices {
		hasToolCalls = hasToolCalls || len(choice.ToolCalls) > 0
		totalToolCalls += len(choice.ToolCalls)

		if choice.Content != "" {
			a.logger.Info("Received content: %s", choice.Content)
			fmt.Println(choice.Content)
		}
	}

	var toolMsgChannel chan llms.MessageContent

	if totalToolCalls == 0 {
		return hasToolCalls, messages
	}

	toolMsgChannel = make(chan llms.MessageContent, totalToolCalls*2)

	for _, choice := range choices {
		if len(choice.ToolCalls) > 0 {
			wg.Add(len(choice.ToolCalls))
			a.processToolCalls(choice, toolMsgChannel, &wg)
		}
	}

	wg.Wait()
	close(toolMsgChannel)

	for toolMsg := range toolMsgChannel {
		messages = append(messages, toolMsg)
	}

	return hasToolCalls, messages
}

func (a *Agent) processToolCalls(
	choice *llms.ContentChoice,
	toolMsgChannel chan llms.MessageContent,
	wg *sync.WaitGroup,
) {
	for _, toolCall := range choice.ToolCalls {
		go func() {
			a.logger.Info("Processing tool call: %s (ID: %s)", toolCall.FunctionCall.Name, toolCall.ID)

			result, err := tools.Execute(toolCall, a.logger)
			if err != nil {
				a.logger.Error("Tool execution failed: %v", err)
				result = fmt.Sprintf(`{"error": "%s"}`, err.Error())
			}

			a.logger.Info("Tool result: %s", result)

			toolMsgChannel <- llms.MessageContent{
				Role: llms.ChatMessageTypeAI,
				Parts: []llms.ContentPart{toolCall},
			}

			toolMsgChannel <- llms.MessageContent{
				Role: llms.ChatMessageTypeTool,
				Parts: []llms.ContentPart{
					llms.ToolCallResponse{
						ToolCallID: toolCall.ID,
						Name:       toolCall.FunctionCall.Name,
						Content:    result,
					},
				},
			}

			wg.Done()
		}()
	}
}

func buildSystemPrompt(instruction string) string {
	return fmt.Sprintf(`
<system>
	<overview>
		%s
	</overview>

	<instructions>
		- When asked to search for patterns, code, or text in files, always use the grep tool.
		- Always exclude .git when using grep tool, unless explicitly asked to search in .git.
		- Analyze the grep results and provide helpful summaries.
	</instructions>
</system>
`, instruction)
}

func (a *Agent) Name() string {
	return a.name
}

func (a *Agent) Description() string {
	return a.description
}

func (a *Agent) Instruction() string {
	return a.instruction
}
