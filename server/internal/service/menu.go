package service

import (
	"context"

	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type IMenu interface {
	Create(ctx context.Context, in input.MenuCreateInput) (output.MenuCreateOutput, error)
	GetList(ctx context.Context) (output.MenuListOutput, error)
	GetTree(ctx context.Context) (output.MenuTreeOutput, error)
	GetDetail(ctx context.Context, in input.MenuDetailInput) (output.MenuDetailOutput, error)
	Update(ctx context.Context, in input.MenuUpdateInput) error
	Delete(ctx context.Context, in input.MenuDetailInput) error
	GetAuthorityMenus(ctx context.Context, in input.MenuAuthorityInput) (output.MenuAuthorityOutput, error)
	SetAuthorityMenus(ctx context.Context, in input.MenuSetAuthorityInput) error
}

var localMenu IMenu

func Menu() IMenu {
	if localMenu == nil {
		panic("service Menu is not registered")
	}
	return localMenu
}

func RegisterMenu(i IMenu) { localMenu = i }
