package workflow_test

import (
	"context"
	"fmt"
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/utils"
	"github.com/magic-lib/workflow/workflow"
	"testing"
)

type Order struct {
	Name  string `json:"name"`
	Group string `json:"group"`
}

func (o *Order) GetOrderName(ctx context.Context, id int) (string, error) {
	if id == 0 {
		return "", fmt.Errorf("err:no id")
	}
	return fmt.Sprintf("%d", id+1), nil
}

func (o *Order) GetMemberGroup(ctx context.Context, id int) (string, error) {
	if id == 0 {
		return "", fmt.Errorf("err:no id")
	}
	return "M8", nil
}
func (o *Order) GetOrderInfo(ctx context.Context, or *Order) (*Order, error) {
	return or, nil
}

var ns = "order"

func registerAction() {
	orderModel := &Order{
		Name: "tianlin999777",
	}
	getOrderNameInterface, err := workflow.ChangeActionInterface[int, string](orderModel.GetOrderName, &workflow.ActionMetaData{
		Namespace:    ns,
		Activity:     "GetOrderName",
		Desc:         "获取订单名称",
		RequiredArgs: []string{"name", "age"},
		Responses:    nil,
	})

	err = workflow.RegisterAction(getOrderNameInterface)
	if err != nil {
		fmt.Println(err)
		return
	}

	getOrderNameInterface, err = workflow.ChangeActionInterface[int, string](orderModel.GetMemberGroup, &workflow.ActionMetaData{
		Namespace:    ns,
		Activity:     "GetMemberGroup",
		Desc:         "获取用户客群",
		RequiredArgs: []string{"name", "age"},
		Responses:    nil,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	err = workflow.RegisterAction(getOrderNameInterface)
	if err != nil {
		fmt.Println(err)
		return
	}
	getOrderNameInterface, err = workflow.ChangeActionInterface[*Order, *Order](orderModel.GetOrderInfo, &workflow.ActionMetaData{
		Namespace:    ns,
		Activity:     "GetOrderInfo",
		Desc:         "获取订单信息",
		RequiredArgs: []string{"name", "group"},
		Responses:    nil,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	err = workflow.RegisterAction(getOrderNameInterface)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func TestActionRegister(t *testing.T) {
	registerAction()

	actionFun, err := workflow.GetAction(ns, "GetOrderName")
	if err != nil {
		fmt.Println(err)
		return
	}
	//functionName := actionFun.Name()
	//fmt.Println(functionName)

	testCases := []*utils.TestStruct{
		{"err", []any{0}, []any{"err:no id"}, func(n int) string {
			_, err := actionFun.Execute(context.Background(), n)
			if err != nil {
				return err.Error()
			}
			return ""
		}},
		{"int", []any{5}, []any{"6"}, func(n int) string {
			intStr, err := actionFun.Execute(context.Background(), n)
			if err != nil {
				return err.Error()
			}
			return conv.String(intStr)
		}},
		{"int2", []any{"7"}, []any{"8"}, func(n int) string {
			fmt.Println("\nexecute:")
			mm, err := actionFun.Execute(context.Background(), "7")
			if err != nil {
				return err.Error()
			}
			return conv.String(mm)
		}},
	}
	utils.TestFunction(t, testCases, nil)
}
