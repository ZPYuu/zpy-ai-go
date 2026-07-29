package graph

import (
	"context"
	"fmt"
	"github.com/bytedance/gopkg/util/logger"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"testing"
	"workspace-zpy-ai-go/biz/ai"
	"workspace-zpy-ai-go/biz/ai/agent"
	"workspace-zpy-ai-go/biz/ai/aitools"
	"workspace-zpy-ai-go/biz/ai/llm"
	"workspace-zpy-ai-go/biz/core"
	"workspace-zpy-ai-go/biz/core/parser"
	"workspace-zpy-ai-go/biz/core/saver"
	"workspace-zpy-ai-go/biz/dal"
	"workspace-zpy-ai-go/biz/graph/node"
	"workspace-zpy-ai-go/biz/logic/chathistory"
	"workspace-zpy-ai-go/biz/manager"
	"workspace-zpy-ai-go/config"
)

func TestWorkflow(t *testing.T) {
	fmt.Println("=== 简化版网站生成工作流 ===")
	if err := RunSimpleWorkflow(); err != nil {
		logger.Errorf("工作流执行失败: %v", err)
	}
}

func TestRunSimpleStateWorkflow(t *testing.T) {
	fmt.Println("=== 简化版网站State生成工作流 ===")
	if err := RunSimpleStateWorkflow(); err != nil {
		logger.Errorf("工作流执行失败: %v", err)
	}
}

func TestRunWorkflowApp(t *testing.T) {
	fmt.Println("=== 网站生成工作流 ===")
	if err := RunSimpleStateWorkflow(); err != nil {
		logger.Errorf("工作流执行失败: %v", err)
	}
}

func TestCodeGenWorkflow_ExecuteWorkflow(t *testing.T) {
	initConfig := config.InitConfig()
	chatModel := llm.NewBaseAiChatModel(initConfig)
	reasoningChatModel := llm.NewReasoningChatModel(initConfig)
	node.InitImageCollectorNode(initConfig, chatModel)
	node.InitRouterNode(chatModel)
	redis := dal.InitRedis(initConfig)
	db := dal.InitDB(initConfig)
	summaryAgentFactory := agent.NewChatSummaryAgentFactory(chatModel)
	chatHistoryService := chathistory.NewChatHistoryService(db, summaryAgentFactory)
	toolManager, err := aitools.NewToolManager()
	if err != nil {
		fmt.Println(err)
	}
	codeGenAgentFactory := agent.NewCodeGenAgentFactory(chatModel, reasoningChatModel, redis, chatHistoryService, toolManager)
	node.InitCodeGeneratorNode(core.NewYiKouAiCodegenFacade(ai.NewYiKouAiCodegenService((*openai.ChatModel)(chatModel)),
		parser.NewCodeParserExecutor(),
		saver.NewCodeFileSaverExecutor(),
		codeGenAgentFactory))
	_, err = ExecuteWorkflow(context.Background(), "创建一个Vue前端项目，包含用户管理和数据展示功能")
	if err != nil {
		fmt.Println(err)
	}
}

func TestCodeGenWorkflow_ExecuteWorkflow2(t *testing.T) {
	initConfig := config.InitConfig()
	chatModel := llm.NewBaseAiChatModel(initConfig)
	reasoningChatModel := llm.NewReasoningChatModel(initConfig)
	redis := dal.InitRedis(initConfig)
	db := dal.InitDB(initConfig)
	client := dal.InitCOSClient(initConfig)
	cosManager := manager.NewCosManager(client, initConfig)
	node.InitImagePlanNode(chatModel)
	node.InitContentImageCollectorNode(initConfig)
	node.InitDiagramCollectorNode(cosManager)
	node.InitLogoCollectorNode(initConfig, cosManager)
	node.InitRouterNode(chatModel)
	summaryAgentFactory := agent.NewChatSummaryAgentFactory(chatModel)
	chatHistoryService := chathistory.NewChatHistoryService(db, summaryAgentFactory)
	toolManager, err := aitools.NewToolManager()
	if err != nil {
		fmt.Println(err)
	}
	codeGenAgentFactory := agent.NewCodeGenAgentFactory(chatModel, reasoningChatModel, redis, chatHistoryService, toolManager)
	node.InitCodeGeneratorNode(core.NewYiKouAiCodegenFacade(ai.NewYiKouAiCodegenService((*openai.ChatModel)(chatModel)),
		parser.NewCodeParserExecutor(),
		saver.NewCodeFileSaverExecutor(),
		codeGenAgentFactory))
	_, err = ExecuteWorkflow(context.Background(), "创建一个简单的个人主页")
	if err != nil {
		fmt.Println(err)
	}
}
