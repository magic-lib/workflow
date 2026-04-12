package workflow

import (
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/templates"
	"github.com/samber/lo"
)

const (
	Variables = "variables" //传入的总变量名
	Arguments = "arguments"
	Responses = "responses"
	Result    = "result" //返回值默认的key
)

func createMap(data any) map[string]any {
	m := make(map[string]any)
	_ = conv.Unmarshal(conv.String(data), &m)
	return m
}

func cloneMap(data map[string]any) map[string]any {
	m := make(map[string]any)
	err := conv.Unmarshal(conv.String(data), &m)
	if err == nil {
		return m
	}
	return lo.Assign(data)
}

func mergeNewArguments(oldArgs map[string]any, args map[string]any) map[string]any {
	if len(args) == 0 {
		return oldArgs
	}
	jsonTemplate := templates.NewJsonMapTemplate()
	newArgs, err := jsonTemplate.Replace(oldArgs, args)
	if err == nil {
		_ = conv.Unmarshal(newArgs, &oldArgs)
	}
	for key, val := range args {
		if _, ok := oldArgs[key]; !ok {
			oldArgs[key] = val
		}
	}
	return oldArgs
}
