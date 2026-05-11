package casbin

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type sCasbin struct{}

func init() {
	service.RegisterCasbin(New())
}

func New() service.ICasbin {
	return &sCasbin{}
}

func (s *sCasbin) GetPolicyPaths(ctx context.Context, in input.CasbinGetPolicyPathsInput) (output.CasbinPolicyPathsOutput, error) {
	var rules []entity.CasbinRule
	err := dao.CasbinRule.Ctx(ctx).
		Where(dao.CasbinRule.Columns().Ptype, "p").
		Where(dao.CasbinRule.Columns().V0, strconv.FormatUint(in.AuthorityId, 10)).
		OrderAsc(dao.CasbinRule.Columns().V1).
		OrderAsc(dao.CasbinRule.Columns().V2).
		Scan(&rules)
	if err != nil {
		return output.CasbinPolicyPathsOutput{}, err
	}

	paths := make([]output.CasbinPolicyPath, 0, len(rules))
	for _, rule := range rules {
		paths = append(paths, output.CasbinPolicyPath{
			Path:   rule.V1,
			Method: rule.V2,
		})
	}
	return output.CasbinPolicyPathsOutput{Paths: paths}, nil
}

func (s *sCasbin) UpdatePolicies(ctx context.Context, in input.CasbinUpdatePoliciesInput) error {
	return dao.CasbinRule.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		authorityID := strconv.FormatUint(in.AuthorityId, 10)
		_, err := dao.CasbinRule.Ctx(ctx).
			TX(tx).
			Where(dao.CasbinRule.Columns().Ptype, "p").
			Where(dao.CasbinRule.Columns().V0, authorityID).
			Delete()
		if err != nil {
			return err
		}

		if len(in.Paths) == 0 {
			return nil
		}

		rows := make([]g.Map, 0, len(in.Paths))
		seen := make(map[string]struct{}, len(in.Paths))
		for _, path := range in.Paths {
			method := strings.ToUpper(path.Method)
			key := path.Path + "\x00" + method
			if path.Path == "" || method == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			rows = append(rows, g.Map{
				dao.CasbinRule.Columns().Ptype: "p",
				dao.CasbinRule.Columns().V0:    authorityID,
				dao.CasbinRule.Columns().V1:    path.Path,
				dao.CasbinRule.Columns().V2:    method,
			})
		}
		if len(rows) == 0 {
			return nil
		}
		_, err = dao.CasbinRule.Ctx(ctx).TX(tx).Data(rows).Insert()
		return err
	})
}
