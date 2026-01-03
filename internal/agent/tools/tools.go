package tools

import "github.com/tmc/langchaingo/llms"

func GetAll() []llms.Tool {
	return []llms.Tool{GrepTool}
}