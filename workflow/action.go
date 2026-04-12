package workflow

import (
	"context"
	"errors"
	"fmt"
	"github.com/magic-lib/go-plat-utils/cond"
	"github.com/magic-lib/go-plat-utils/plugins"
	"github.com/magic-lib/go-plat-utils/utils"
	"reflect"

	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/samber/lo"
	"github.com/tidwall/gjson"
)

type (
	ActionInterface interface {
		plugins.Plugin
		ActionMetaData() *ActionMetaData //定义具体的动作属性
	}
)

type (
	// ActionMetaData 动作的元数据配置（集中管理所有描述性字段）
	ActionMetaData struct {
		Namespace    string         `yaml:"namespace" json:"namespace,omitempty"` // 避免相同的activity名称冲突，默认为空，则为顶级方法
		Activity     string         `yaml:"activity" json:"activity"`             // 活动名,对应执行的相应方法
		Desc         string         `yaml:"desc" json:"desc"`                     // 动作描述
		RequiredArgs []string       `yaml:"required_args" json:"required_args"`   // 必传参数键，主要是做前期检查用，避免调用方法后才报错, 是jsonPath
		ArgumentType reflect.Type   `yaml:"-" json:"-"`                           // 输入参数类型，这样可以保证使用golang的类型
		Responses    []ReturnConfig `yaml:"responses" json:"responses"`           // 返回参数元数据，做检查用
	}

	// ReturnConfig 返回参数元数据（描述返回字段的结构）
	ReturnConfig struct {
		Name     string `yaml:"name" json:"name"`         // 返回字段名称
		Required bool   `yaml:"required" json:"required"` // 是否必须返回该字段
	}
)

// 检查输入参数是否符合要求
func (am *ActionMetaData) checkArguments(arguments any) error {
	if am.Activity == "" {
		return errors.New("activity cannot be empty")
	}

	// 检查参数类型是否匹配
	if am.ArgumentType != nil {
		if _, err1 := conv.ConvertForType(am.ArgumentType, arguments); err1 != nil {
			return fmt.Errorf("arguments type does not match required type: %v", am.ArgumentType)
		}
	}

	// 检查必填参数
	if len(am.RequiredArgs) > 0 {
		missingArgs := am.findMissingRequiredArgs(arguments)
		if len(missingArgs) > 0 {
			return fmt.Errorf("%s/%s missing required arguments: %v", am.Namespace, am.Activity, missingArgs)
		}
	}

	return nil
}

// 检查返回数据是否符合要求
func (am *ActionMetaData) checkResponses(retData any) error {
	if len(am.Responses) == 0 {
		return nil
	}

	missingFields := am.findMissingRequiredFields(retData)
	if len(missingFields) > 0 {
		return fmt.Errorf("%s/%s missing required response fields: %v", am.Namespace, am.Activity, missingFields)
	}
	return nil
}

func (am *ActionMetaData) Name() string {
	return am.Activity
}

// Execute 执行动作并返回结果
func (am *ActionMetaData) Execute(ctx context.Context, arguments any) (any, error) {
	// 1. 验证输入参数
	if err := am.checkArguments(arguments); err != nil {
		return nil, fmt.Errorf("%s/%s invalid arguments: %w", am.Namespace, am.Activity, err)
	}

	oneFunction, err := getFunction(am.Namespace, am.Activity)
	if err != nil || oneFunction == nil {
		return nil, fmt.Errorf("%s/%s failed to load action: %w", am.Namespace, am.Activity, err)
	}

	// 3. 转换参数并执行动作
	retData, err := am.executeAction(ctx, oneFunction, arguments)
	if err != nil {
		return retData, fmt.Errorf("%s/%s action execution failed: %w", am.Namespace, am.Activity, err)
	}

	// 4. 验证返回数据
	if err = am.checkResponses(retData); err != nil {
		return retData, fmt.Errorf("%s/%s invalid response data: %w", am.Namespace, am.Activity, err)
	}

	return retData, nil
}

// 执行动作的内部方法，处理参数转换
func (am *ActionMetaData) executeAction(ctx context.Context, action utils.ContextAnyHandler, arguments any) (any, error) {
	// 如果指定了参数类型且可以转换，则使用转换后的参数
	if am.ArgumentType != nil {
		if convertedArgs, err := conv.ConvertForType(am.ArgumentType, arguments); err == nil {
			return action(ctx, convertedArgs)
		}
	}
	// 使用原始参数执行
	return action(ctx, arguments)
}

// 查找缺失的必填参数
func (am *ActionMetaData) findMissingRequiredArgs(arguments any) []string {
	jsonStr := conv.String(arguments)
	if !cond.IsJson(jsonStr) {
		return nil
	}

	missing := make([]string, 0)

	lo.ForEach(am.RequiredArgs, func(key string, _ int) {
		if !gjson.Get(jsonStr, key).Exists() {
			missing = append(missing, key)
		}
	})

	return missing
}

// 查找缺失的必填返回字段
func (am *ActionMetaData) findMissingRequiredFields(retData any) []string {
	jsonStr := conv.String(retData)
	if !cond.IsJson(jsonStr) {
		return nil
	}

	missing := make([]string, 0)
	lo.ForEach(am.Responses, func(config ReturnConfig, _ int) {
		if config.Name == "" || !config.Required {
			return
		}

		if !gjson.Get(jsonStr, config.Name).Exists() {
			missing = append(missing, config.Name)
		}
	})

	return missing
}
