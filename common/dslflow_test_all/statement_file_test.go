package dslflow_test_all

import (
	"context"
	"fmt"
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/workflow/common/dslflow"
	"os"
	"testing"
)

type LoginActionLogic struct {
}

type LoginReq struct {
	Mobile       string `json:"mobile" desc:"手机号" v:"required#手机号不能为空"`
	Code         string `json:"code" desc:"验证码" v:"required#验证码不能为空"`
	Nrc          string `json:"nrc" desc:"nrc"`
	Ip           string `json:"ip,optional"`
	AgentId      int    `json:"agent_id,optional"`
	Source       string `json:"source,optional"`
	PromotionStr string `json:"promotion_str,optional"`
}

type LoginActionContext struct {
	IsBuildData bool
	UserInput   *LoginReq
}

func NewLoginActionLogic() *LoginActionLogic {
	return &LoginActionLogic{}
}
func (l *LoginActionLogic) CheckCode(ctx context.Context, actionCtx *LoginActionContext) (bool, error) {
	if actionCtx == nil || actionCtx.UserInput == nil {
		return false, fmt.Errorf("service login failed: req is nil")
	}

	fmt.Println(actionCtx.UserInput.Mobile)

	if actionCtx.UserInput.Mobile != "123456" {
		return false, fmt.Errorf("service login failed: mobile is not correct")
	}

	return true, nil
}

func registerNewActivity() {
	loginActivity := NewLoginActionLogic()
	checkCodeInterface, err := dslflow.ChangeActionInterface[*LoginActionContext, bool](loginActivity.CheckCode, &dslflow.ActionMetadata{
		Activity:             "check-code",
		RequiredArgumentKeys: []string{"UserInput.mobile"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// 可以放一起进行注册
	actionList := []dslflow.ActionInterface{
		checkCodeInterface,
	}

	for _, v := range actionList {
		err = dslflow.RegisterAction(v)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}
func TestStatementFromFile(t *testing.T) {

	registerNewActivity()

	configFile, err := os.ReadFile("/Volumes/MacintoshData/workspace/goland-framework/code/magic-lib/workflow/common/dslflow_test_all/workflow_file.yaml")
	if err != nil {
		return
	}
	var workflow dslflow.Workflow
	jsonStr, err := conv.YamlToJson(configFile)
	if err != nil {
		return
	}
	err = conv.Unmarshal(string(jsonStr), &workflow)
	if err != nil {
		return
	}

	fmt.Println(workflow)

	result, err := workflow.Execute(context.Background(), map[string]any{
		"arguments": map[string]any{
			"UserInput": map[string]any{
				"mobile": "123456",
			},
		},
	})

	fmt.Println(result, err)

}
