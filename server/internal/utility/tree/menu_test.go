package tree_test

import (
	"testing"

	"github.com/gogf/gf/v2/test/gtest"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/utility/tree"
)

func TestBuildMenus(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		menus := tree.BuildMenus([]entity.SysBaseMenus{
			{Id: 3, ParentId: 1, Path: "/system/user", Name: "SystemUser", Component: "system/user/index", Sort: 2, Title: "用户管理", Icon: "users"},
			{Id: 1, ParentId: 0, Path: "/system", Name: "System", Component: "Layout", Sort: 1, Title: "系统管理", Icon: "settings", KeepAlive: 1},
			{Id: 2, ParentId: 1, Path: "/system/menu", Name: "SystemMenu", Component: "system/menu/index", Sort: 1, Title: "菜单管理", Hidden: 1},
			{Id: 4, ParentId: 0, Path: "/dashboard", Name: "Dashboard", Component: "dashboard/index", Sort: 0, Title: "Dashboard"},
		})

		t.Assert(len(menus), 2)
		t.Assert(menus[0].Path, "/dashboard")
		t.Assert(menus[1].Path, "/system")
		t.Assert(menus[1].Meta.KeepAlive, true)
		t.Assert(len(menus[1].Children), 2)
		t.Assert(menus[1].Children[0].Path, "/system/menu")
		t.Assert(menus[1].Children[0].Hidden, true)
		t.Assert(menus[1].Children[1].Path, "/system/user")
	})
}
