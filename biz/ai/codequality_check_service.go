package ai

import (
	"context"
	ai "workspace-zpy-ai-go/biz/ai/aimodel"
)

type CodeQualityCheckService interface {
	CheckCodeQuality(ctx context.Context, userMessage string) (ai.QualityResult, error)
}
