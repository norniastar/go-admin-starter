package casbin

import (
	"context"

	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) GetPolicyPaths(ctx context.Context, req *v1.CasbinGetPolicyPathsReq) (res *v1.CasbinGetPolicyPathsRes, err error) {
	out, err := service.Casbin().GetPolicyPaths(ctx, input.CasbinGetPolicyPathsInput{
		AuthorityId: req.AuthorityId,
	})
	if err != nil {
		return nil, err
	}
	paths := make([]v1.CasbinPolicyPath, 0, len(out.Paths))
	for _, path := range out.Paths {
		paths = append(paths, v1.CasbinPolicyPath{
			Path:   path.Path,
			Method: path.Method,
		})
	}
	return &v1.CasbinGetPolicyPathsRes{Paths: paths}, nil
}

func (c *Controller) UpdatePolicies(ctx context.Context, req *v1.CasbinUpdatePoliciesReq) (res *v1.CasbinUpdatePoliciesRes, err error) {
	paths := make([]input.CasbinPolicyPath, 0, len(req.Paths))
	for _, path := range req.Paths {
		paths = append(paths, input.CasbinPolicyPath{
			Path:   path.Path,
			Method: path.Method,
		})
	}
	return nil, service.Casbin().UpdatePolicies(ctx, input.CasbinUpdatePoliciesInput{
		AuthorityId: req.AuthorityId,
		Paths:       paths,
	})
}
