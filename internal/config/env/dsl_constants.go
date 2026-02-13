package env

import "github.com/HeyReyHR/app/platform/dsl/cel"

type DSLConfig struct{}

func NewDSLConfig() *DSLConfig {
	return &DSLConfig{}
}

func (c *DSLConfig) GetTargetingVariables() []cel.Variable {
	return defaultDSLVariables["targeting"]
}

func (c *DSLConfig) GetGuardrailVariables() []cel.Variable {
	return defaultDSLVariables["guardrail"]
}

var defaultDSLVariables = map[string][]cel.Variable{
	"targeting": {
		{Name: "country", Type: "string"},
		{Name: "platform", Type: "string"},
		{Name: "app_version", Type: "string"},
		{Name: "age", Type: "int"},
		{Name: "is_premium", Type: "bool"},
	},
	"guardrail": {
		{Name: "error_rate", Type: "double"},
		{Name: "load_time_p95", Type: "double"},
		{Name: "conversion_rate", Type: "double"},
	},
}
