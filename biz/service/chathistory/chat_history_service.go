package chathistory

import (
	"context"
	"time"
	"workspace-zpy-ai-go/biz/ai/store"
	"workspace-zpy-ai-go/biz/dal/model"
	"workspace-zpy-ai-go/biz/model/api/chathistory"
	"workspace-zpy-ai-go/biz/model/api/common"
	"workspace-zpy-ai-go/biz/model/enum"
	"workspace-zpy-ai-go/biz/model/vo"
)

type IChatHistoryService interface {
	AddChatMessage(ctx context.Context, appId int64, message string, messageType enum.ChatHistoryMessageTypeEnum, userId int64) error
	DeleteByAppId(ctx context.Context, appId int64) error
	ListAppChatHistoryByPage(ctx context.Context, appId int64, pageSize int32, lastCreateTime time.Time, loginUser *vo.UserVo) (*common.PageResponse[*model.ChatHistory], error)
	ListAllChatHistoryByPageForAdmin(ctx context.Context, pageNum int32, pageSize int32, queryRequest *chathistory.YiKouChatHistoryQueryRequest) (*common.PageResponse[*model.ChatHistory], error)
	LoadChatHistoryToMemory(ctx context.Context, appId int64, chatMemoryHelper *store.MemoryStoreHelper, maxCount int) (int, error)
}
