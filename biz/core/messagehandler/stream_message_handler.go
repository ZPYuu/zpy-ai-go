package messagehandler

import (
	"encoding/json"
	"strings"
	"workspace-zpy-ai-go/biz/service/chathistory"

	"workspace-zpy-ai-go/biz/ai/aimodel/aimessage"
	"workspace-zpy-ai-go/biz/ai/aitools"

	"github.com/cloudwego/hertz/pkg/common/hlog"
)

type StreamHandler interface {
	Handle(chunk string) string
	GetChatHistory() string
}

type SimpleTextStreamHandler struct {
	chatHistoryService chathistory.IChatHistoryService
	appId              int64
	userId             int64
	responseBuilder    strings.Builder
}

func NewSimpleTextStreamHandler(chatHistoryService chathistory.IChatHistoryService, appId int64, userId int64) *SimpleTextStreamHandler {
	return &SimpleTextStreamHandler{
		chatHistoryService: chatHistoryService,
		appId:              appId,
		userId:             userId,
		responseBuilder:    strings.Builder{},
	}
}

func (h *SimpleTextStreamHandler) Handle(chunk string) string {
	h.responseBuilder.WriteString(chunk)
	return chunk
}

func (h *SimpleTextStreamHandler) GetChatHistory() string {
	return h.responseBuilder.String()
}

type JsonMessageStreamHandler struct {
	chatHistoryService chathistory.IChatHistoryService
	toolManager        *aitools.ToolManager
	appId              int64
	userId             int64
	seenToolIds        map[string]bool
	chatHistoryBuilder strings.Builder
}

func NewJsonMessageStreamHandler(chatHistoryService chathistory.IChatHistoryService, toolManager *aitools.ToolManager, appId int64, userId int64) *JsonMessageStreamHandler {
	return &JsonMessageStreamHandler{
		chatHistoryService: chatHistoryService,
		toolManager:        toolManager,
		appId:              appId,
		userId:             userId,
		seenToolIds:        make(map[string]bool),
		chatHistoryBuilder: strings.Builder{},
	}
}

// Handle 处理流式消息，直接透传原始JSON给前端
// 前端根据消息类型做不同的UI渲染
func (h *JsonMessageStreamHandler) Handle(chunk string) string {
	// 一次性解析类型和数据，避免二次 JSON 反序列化
	var base struct {
		Type aimessage.StreamMessageType `json:"type"`
		Data string                      `json:"data"`
	}
	if err := json.Unmarshal([]byte(chunk), &base); err != nil {
		hlog.Errorf("解析JSON消息失败: %v", err)
		return ""
	}

	// 根据消息类型构建聊天历史
	switch base.Type {
	case aimessage.AIResponse:
		h.chatHistoryBuilder.WriteString(base.Data)
	case aimessage.Reasoning:
		h.chatHistoryBuilder.WriteString("\n\n<details>\n<summary>深度思考</summary>\n\n" + base.Data + "\n\n</details>\n\n")
	default:
		// ToolRequest / ToolExecuted 等复杂类型仍需完整解析
		h.buildChatHistory(base.Type, chunk)
	}

	// 直接透传原始JSON给前端，前端根据type做不同渲染
	return chunk
}

// buildChatHistory 构建聊天历史文本，用于持久化存储（仅处理 ToolRequest/ToolExecuted 等复杂类型）
func (h *JsonMessageStreamHandler) buildChatHistory(msgType aimessage.StreamMessageType, chunk string) {
	switch msgType {
	case aimessage.ToolRequest:
		var msg aimessage.ToolRequestMessage
		if err := json.Unmarshal([]byte(chunk), &msg); err != nil {
			return
		}
		toolId := msg.Id
		toolName := msg.Name
		if toolId != "" && !h.seenToolIds[toolId] {
			h.seenToolIds[toolId] = true
			if h.toolManager != nil {
				tool := h.toolManager.GetTool(toolName)
				if tool != nil {
					h.chatHistoryBuilder.WriteString(tool.GenerateToolRequestResponse())
				}
			}
		}

	case aimessage.ToolExecuted:
		var msg aimessage.ToolExecutedMessage
		if err := json.Unmarshal([]byte(chunk), &msg); err != nil {
			return
		}
		toolName := msg.Name
		arguments := msg.Arguments
		if h.toolManager != nil {
			tool := h.toolManager.GetTool(toolName)
			if tool != nil {
				result := tool.GenerateToolExecutedResult(arguments)
				h.chatHistoryBuilder.WriteString("\n\n" + result + "\n\n")
			}
		}
	}
}

func (h *JsonMessageStreamHandler) GetChatHistory() string {
	return h.chatHistoryBuilder.String()
}
