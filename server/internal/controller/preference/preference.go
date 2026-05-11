package preference

import (
	"context"
	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }
func (c *Controller) GetCurrent(ctx context.Context, req *v1.UserPreferenceGetCurrentReq) (*v1.UserPreferenceGetCurrentRes, error) {
	out, err := service.Preference().GetCurrent(ctx)
	return &v1.UserPreferenceGetCurrentRes{Preferences: out}, err
}
func (c *Controller) UpdateCurrent(ctx context.Context, req *v1.UserPreferenceUpdateCurrentReq) (*v1.UserPreferenceUpdateCurrentRes, error) {
	return nil, service.Preference().UpdateCurrent(ctx, input.PreferenceUpdateInput{ThemeMode: req.ThemeMode, SidebarMode: req.SidebarMode, LayoutMode: req.LayoutMode})
}
