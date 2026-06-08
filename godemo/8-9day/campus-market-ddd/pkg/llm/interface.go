package llm

import "context"

type LLMClient interface{
	Chat(ctx context.Context, systemPrompt, userMessage string)(string,error)
	ChatStream(ctx context.Context, systemPrompt, userMessage string)(<-chan string,<-chan error)
}

