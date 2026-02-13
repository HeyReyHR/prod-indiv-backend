package dsl

import (
	"context"

	"github.com/HeyReyHR/app/platform/dsl/cel"
)

type DslCel interface {
	AddDSLEnv(ctx context.Context, envType cel.EnvType, variables []cel.Variable) error
	Validate(ctx context.Context, envType cel.EnvType, expr string) error
	Evaluate(ctx context.Context, envType cel.EnvType, expr string, vars map[string]interface{}) (bool, error)
}
