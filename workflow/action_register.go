package workflow

import (
	"context"
	"fmt"
	"github.com/magic-lib/go-plat-utils/plugins"
	"github.com/magic-lib/go-plat-utils/utils"
	"reflect"
)

type bindMethodAdapter struct {
	method     utils.ContextAnyHandler //action执行的具体方法
	actionMeta *ActionMetaData
}

func (m *bindMethodAdapter) Name() string {
	return m.actionMeta.Name()
}
func (m *bindMethodAdapter) Execute(ctx context.Context, params any) (any, error) {
	return m.actionMeta.Execute(ctx, params)
}
func (m *bindMethodAdapter) ActionMetaData() *ActionMetaData {
	return m.actionMeta
}

// ChangeActionInterface 转换为ActionInterface
func ChangeActionInterface[I, O any](method any, ac *ActionMetaData) (ActionInterface, error) {
	if ac == nil || method == nil {
		return nil, fmt.Errorf("data or method is nil")
	}
	if ac.Activity == "" {
		return nil, fmt.Errorf("activity name is empty")
	}

	newMethod, err := utils.ContextMethodToAnyHandler[I, O](method)
	if err != nil {
		return nil, err
	}
	if ac.ArgumentType == nil {
		var zero I
		ac.ArgumentType = reflect.TypeOf(zero)
	}

	return &bindMethodAdapter{
		actionMeta: ac,
		method:     newMethod,
	}, nil
}

// RegisterAction 注册全局Action方法
func RegisterAction(ai ActionInterface) error {
	if ai == nil {
		return fmt.Errorf("ai is nil")
	}
	am := ai.ActionMetaData()
	if am == nil || am.Activity == "" {
		return fmt.Errorf("activity name is empty")
	}
	return plugins.Register(am.Namespace, ai)
}

func getFunction(ns string, activity string) (utils.ContextAnyHandler, error) {
	ai, err := plugins.Load(ns, activity)
	if err != nil {
		return nil, fmt.Errorf("activity err: %v is not registered, ns:%s, activity:%s", err, ns, activity)
	}
	am, ok := ai.(*bindMethodAdapter)
	if ok {
		return am.method, nil
	}
	return nil, nil
}

// GetAction 获取Action方法
func GetAction(ns string, activity string) (ActionInterface, error) {
	ai, err := plugins.Load(ns, activity)
	if err != nil {
		return nil, fmt.Errorf("activity err: %v is not registered, ns:%s, activity:%s", err, ns, activity)
	}
	am, ok := ai.(ActionInterface)
	if ok {
		return am, nil
	}
	return nil, fmt.Errorf("activity %s is not registered, ns:%s, activity:%s", activity, ns, activity)
}
