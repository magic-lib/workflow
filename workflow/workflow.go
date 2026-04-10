package workflow

import "github.com/magic-lib/go-plat-utils/utils/httputil/param"

type (
	Workflow struct {
		Name            string         `yaml:"name" json:"name"`
		Desc            string         `yaml:"desc" json:"desc"`
		ActionKeyPrefix string         `yaml:"resp_key_prefix" json:"resp_key_prefix"` //action返回的key的前缀
		Variables       []*ParamConfig `yaml:"variables" json:"variables,omitempty"`   //传入的所有变量参数，包括可以设置某一步的参数
		Root            []*Activity    `yaml:"root" json:"root,omitempty"`             //启动的根目录
		Activities      []*Activity    `yaml:"activities" json:"activities,omitempty"` //公共的activity资源，用于公共执行的部分,比如公共打日志，可以提高使用率
		Responses       map[string]any `yaml:"responses" json:"responses,omitempty"`   //请求最终返回的结构
	}

	ParamConfig struct {
		Key            string                `yaml:"key" json:"key"`
		Value          any                   `yaml:"value" json:"value"`
		OverridePolicy param.KeySourcePolicy `yaml:"override_policy" json:"override_policy"`
	}
)
