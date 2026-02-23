package cel

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/cel-go/cel"
	"go.uber.org/zap"
)

type EnvType string

type dsl struct {
	logger Logger
	envs   map[EnvType]*cel.Env
	mu     sync.RWMutex
}

type Variable struct {
	Name string
	Type string
}

type Logger interface {
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
}

func NewDsl(logger Logger) *dsl {
	return &dsl{
		logger: logger,
		envs:   make(map[EnvType]*cel.Env),
	}
}

// AddDSLEnv - adds new env variables to dsl parser
func (d *dsl) AddDSLEnv(ctx context.Context, envType EnvType, variables []Variable) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	var opts []cel.EnvOption
	for _, v := range variables {
		celType, err := stringTypeToCELType(v.Type)
		if err != nil {
			return fmt.Errorf("invalid type for variable %s: %w", v.Name, err)
		}

		opts = append(opts, cel.Variable(v.Name, celType))
	}

	env, err := cel.NewEnv(opts...)
	if err != nil {
		d.logger.Error(ctx, "Failed to create DSL environment",
			zap.String("env_type", string(envType)),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create env: %w", err)
	}

	d.envs[envType] = env

	d.logger.Info(ctx, "DSL environment registered",
		zap.String("env_type", string(envType)),
	)

	return nil
}

// Validate - validate expression
func (d *dsl) Validate(ctx context.Context, envType EnvType, expr string) error {
	d.mu.RLock()
	dslEnv, ok := d.envs[envType]
	d.mu.RUnlock()

	if !ok {
		return fmt.Errorf("env type %s not registered", envType)
	}

	_, issues := dslEnv.Compile(expr)
	if issues != nil && issues.Err() != nil {
		d.logger.Error(ctx, "DSL validation failed",
			zap.String("env_type", string(envType)),
			zap.String("expression", expr),
			zap.Error(issues.Err()),
		)
		return issues.Err()
	}

	return nil
}

// Evaluate - evaluate expression
func (d *dsl) Evaluate(ctx context.Context, envType EnvType, expr string, vars map[string]interface{}) (bool, error) {
	d.mu.RLock()
	dslEnv, ok := d.envs[envType]
	d.mu.RUnlock()

	if !ok {
		return false, fmt.Errorf("env type %s not registered", envType)
	}

	ast, issues := dslEnv.Compile(expr)
	if issues != nil && issues.Err() != nil {
		return false, issues.Err()
	}

	prg, err := dslEnv.Program(ast)
	if err != nil {
		return false, err
	}

	out, _, err := prg.Eval(vars)
	if err != nil {
		d.logger.Error(ctx, "DSL evaluation failed",
			zap.String("env_type", string(envType)),
			zap.String("expression", expr),
			zap.Error(err),
		)
		return false, err
	}

	result := out.Value().(bool)

	d.logger.Info(ctx, "DSL evaluation successful",
		zap.String("env_type", string(envType)),
		zap.String("expression", expr),
		zap.Any("result", result),
	)

	return result, nil
}

func stringTypeToCELType(typeStr string) (*cel.Type, error) {
	switch typeStr {
	case "string":
		return cel.StringType, nil
	case "int":
		return cel.IntType, nil
	case "double", "float":
		return cel.DoubleType, nil
	case "bool", "boolean":
		return cel.BoolType, nil
	case "map_metrics":
		return cel.MapType(cel.StringType, cel.DoubleType), nil
	case "map_any":
		return cel.MapType(cel.StringType, cel.AnyType), nil
	default:
		return nil, fmt.Errorf("unsupported type: %s", typeStr)
	}
}
