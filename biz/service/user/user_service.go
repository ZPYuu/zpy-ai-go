package user

import (
	"context"
	"github.com/cloudwego/hertz/pkg/app"
	"workspace-zpy-ai-go/biz/dal/model"
	"workspace-zpy-ai-go/biz/model/api/common"
	api "workspace-zpy-ai-go/biz/model/api/user"
	"workspace-zpy-ai-go/biz/model/vo"
)

type IUserService interface {
	UserRegister(ctx context.Context, req *api.YiKouUserRegisterRequest) (int64, error)
	GetEncryptPassword(ctx context.Context, password string) string
	GetLoginUserVo(ctx context.Context, c *app.RequestContext) (vo.UserVo, error)
	UserLogin(ctx context.Context, req *api.YiKouUserLoginRequest, c *app.RequestContext) (vo.UserVo, error)
	Logout(ctx context.Context, c *app.RequestContext) error
	AddUser(ctx context.Context, req *api.YiKouUserAddRequest) (int64, error)
	GetUser(ctx context.Context, id int64) (*model.User, error)
	GetUserVo(ctx context.Context, id int64) (vo.UserVo, error)
	DeleteUser(ctx context.Context, id int64) (bool, error)
	UpdateUser(ctx context.Context, req *api.YiKouUserUpdateRequest) (bool, error)
	ListUserVoByPage(ctx context.Context, req *api.YiKouUserQueryRequest) (*common.PageResponse[vo.UserVo], error)
}
