package service

import (
	"context"

	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type ICasbin interface {
	GetPolicyPaths(ctx context.Context, in input.CasbinGetPolicyPathsInput) (output.CasbinPolicyPathsOutput, error)
	UpdatePolicies(ctx context.Context, in input.CasbinUpdatePoliciesInput) error
}

var localCasbin ICasbin

func Casbin() ICasbin {
	if localCasbin == nil {
		panic("service Casbin is not registered")
	}
	return localCasbin
}

func RegisterCasbin(i ICasbin) {
	localCasbin = i
}
