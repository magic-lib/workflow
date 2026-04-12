package workflow_test

import (
	"context"
	"fmt"
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/workflow/workflow"
	"testing"
)

func buildActivity() *workflow.Activity {
	oneActivity := workflow.Activity{
		Id:        "activity3",
		Desc:      "测试活动1",
		Namespace: ns,
		Activity:  "GetOrderInfo",
		Arguments: []*workflow.ParamConfig{
			{
				Key:   "name",
				Value: "tianlin",
			},
			{
				Key:   "group",
				Value: "{{activity2.responses}}",
			},
		},
		InvokeArgument: "",
		Responses: map[string]any{
			"name":   "{{name}}",
			"result": "{{ret_result}}",
		},
		Hooks: workflow.LifecycleHooks{},
		Control: workflow.Control{
			When: "activity2\\.responses=='M8' && activity1\\.responses=='7'",
			WhenDepends: []*workflow.Activity{
				{
					Id:             "activity1",
					Desc:           "获取订单名字",
					Namespace:      ns,
					Activity:       "GetOrderName",
					InvokeArgument: "{{id}}",
				},
				{
					Id:             "activity2",
					Desc:           "获取用户客群",
					Namespace:      ns,
					Activity:       "GetMemberGroup",
					InvokeArgument: "{{id}}",
				},
			},
		},
	}

	//oneActivity.WithReturnKeyPrefix("RULL_ONE_")

	return &oneActivity
}

func TestOneActivity(t *testing.T) {
	registerAction()

	oneActivity := buildActivity()
	oneReturn, err := oneActivity.Execute(context.Background(), map[string]any{
		"id": 6,
	})

	fmt.Println(conv.String(oneReturn), err)

}
