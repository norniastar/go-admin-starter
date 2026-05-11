package casbin

import (
	"context"
	"strconv"
	"strings"

	"github.com/nornia/go-admin-starter/server/internal/dao"
)

func Enforce(ctx context.Context, authorityID uint64, path string, method string) (bool, error) {
	count, err := dao.CasbinRule.Ctx(ctx).
		Where(dao.CasbinRule.Columns().Ptype, "p").
		Where(dao.CasbinRule.Columns().V0, strconv.FormatUint(authorityID, 10)).
		Where(dao.CasbinRule.Columns().V1, path).
		Where(dao.CasbinRule.Columns().V2, strings.ToUpper(method)).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
