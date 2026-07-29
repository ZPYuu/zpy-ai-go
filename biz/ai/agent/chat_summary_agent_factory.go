package agent

import (
	"workspace-zpy-ai-go/biz/ai"
	"workspace-zpy-ai-go/biz/ai/llm"
	"workspace-zpy-ai-go/biz/monitor"
)

type ChatSummaryAgentFactory struct {
	chatModel        *llm.ChatModelWrapper
	metricsCollector *monitor.AiModelMetricsCollector
}

func NewChatSummaryAgentFactory(chatModel *llm.ChatModelWrapper, metricsCollector *monitor.AiModelMetricsCollector) *ChatSummaryAgentFactory {
	return &ChatSummaryAgentFactory{
		chatModel:        chatModel,
		metricsCollector: metricsCollector,
	}
}

var chatSummaryAgentInstance *ChatSummaryAgent

func (f *ChatSummaryAgentFactory) GetChatSummaryAgent() ai.ChatSummaryService {
	return NewChatSummaryAgent(
		f.chatModel,
		f.metricsCollector,
	)
}
