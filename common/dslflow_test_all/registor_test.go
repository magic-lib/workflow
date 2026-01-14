package dslflow_test_all

import (
	"context"
	"fmt"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/utils"
	"github.com/magic-lib/workflow/common/dslflow"
	"testing"
)

type Order struct {
	Name string `json:"name"`
}

func (o *Order) GetOrderName(ctx context.Context, id int) (string, error) {
	if id == 0 {
		return "", fmt.Errorf("err:no id")
	}
	return fmt.Sprintf("%d", id+1), nil
}

var ns = "order"
var actionName = "GetOrderName"

func registerAction() {
	orderModel := &Order{
		Name: "tianlin999777",
	}
	getOrderNameInterface, err := dslflow.ChangeActionInterface[int, string](orderModel.GetOrderName, &dslflow.ActionMetadata{
		Namespace:            ns,
		Activity:             actionName,
		RequiredArgumentKeys: []string{"name"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// 可以放一起进行注册
	actionList := []dslflow.ActionInterface{
		getOrderNameInterface,
	}

	for _, v := range actionList {
		err = dslflow.RegisterAction(v)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}

func TestActionRegister(t *testing.T) {
	registerAction()

	actionFun, err := dslflow.GetAction(ns, actionName)
	if err != nil {
		fmt.Println(err)
		return
	}
	actionData := actionFun.ActionMetadata()
	fmt.Println(conv.String(actionData))

	testCases := []*utils.TestStruct{
		{"err", []any{0}, []any{"err:no id"}, func(n int) string {
			_, err := actionFun.ActionExecute(context.Background(), n)
			if err != nil {
				return err.Error()
			}
			return ""
		}},
		{"int", []any{5}, []any{"6"}, func(n int) string {
			intStr, err := actionFun.ActionExecute(context.Background(), n)
			if err != nil {
				return err.Error()
			}
			return conv.String(intStr)
		}},
		{"int2", []any{"7"}, []any{"8"}, func(n int) string {
			fmt.Println("\nexecute:")
			mm, err := actionData.Execute(context.Background(), "7")
			if err != nil {
				return err.Error()
			}
			return conv.String(mm)
		}},
	}
	utils.TestFunction(t, testCases, nil)
}

func ApplyMethod() {
	orderModel := &Order{
		Name: "tianlin999",
	}

	// 1. 创建打桩器
	patch := gomonkey.NewPatches()
	defer patch.Reset() // 测试结束后恢复原函数，避免影响其他测试

	// 2. 打桩：替换 GetUserID 函数，当输入为 "alice" 时返回 100
	temp := patch.ApplyMethod(orderModel, actionName, func(o *Order, ctx context.Context, id int) (string, error) {
		fmt.Println("add patches", id, "success", o.Name)
		return "success", nil
	})

	fmt.Println(temp)
}
