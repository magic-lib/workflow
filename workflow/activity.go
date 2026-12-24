package workflow

import (
	"context"
	"fmt"
	"github.com/emicklei/go-restful/v3/log"
	"github.com/magic-lib/go-plat-cache/cache"
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/crypto"
	"github.com/magic-lib/go-plat-utils/goroutines"
	"github.com/magic-lib/go-plat-utils/templates"
	"github.com/magic-lib/go-plat-utils/templates/ruleengine"
	"github.com/magic-lib/go-plat-utils/utils/httputil/param"
	"github.com/samber/lo"
	"time"
)

var (
	activityCacheTime = 5 * time.Minute
	activityCache     = cache.NewMemGoCache[map[string]any](activityCacheTime, 10*time.Minute)
)

type (
	// Activity 单个 action 配置
	Activity struct {
		Id             string         `yaml:"id" json:"id,omitempty"` // 唯一标识，用于区分多个action
		Desc           string         `yaml:"desc" json:"desc,omitempty"`
		Namespace      string         `yaml:"namespace" json:"namespace,omitempty"`
		Activity       string         `yaml:"activity" json:"activity,omitempty"`
		Arguments      []*ParamConfig `yaml:"arguments" json:"arguments,omitempty"`
		InvokeArgument string         `yaml:"invoke_arg_template" json:"invoke_arg_template,omitempty"` // 如果参数直接是数字的话，则这里需要改为获取数字类型
		Responses      map[string]any `yaml:"responses" json:"responses"`                               // 返回的参数map，可以自定义添加内容，比如命名转换
		Hooks          LifecycleHooks `yaml:"hooks" json:"hooks,omitempty"`                             // activity执行时的钩子程序
		Control        Control        `yaml:"control" json:"control,omitempty"`                         // 该activity的控制面板
	}
)

// mergeArguments 合并默认参数到输入参数
func (ac *Activity) mergeArguments(args map[string]any) map[string]any {
	if len(ac.Arguments) == 0 { //没有默认配置，则直接返回
		return args
	}
	keyFieldConfigs := make(map[string]param.KeySourcePolicy)
	backendConfig := make(map[string]any)
	lo.ForEach(ac.Arguments, func(arg *ParamConfig, _ int) {
		if arg.OverridePolicy == "" {
			arg.OverridePolicy = param.KeyPolicyFrontendPriority
		}
		keyFieldConfigs[arg.Key] = arg.OverridePolicy
		backendConfig[arg.Key] = arg.Value
	})
	jsonTemplate := templates.NewJsonMapTemplate()
	newArgs, err := jsonTemplate.Replace(backendConfig, args)
	if err == nil {
		_ = conv.Unmarshal(newArgs, &backendConfig)
	}
	configManager := param.NewDynamicConfigManager(keyFieldConfigs)
	return configManager.MergeMap(args, backendConfig, backendConfig)
}

func (ac *Activity) getResponseStoreKey(keyPrefix string) string {
	activityName := ""
	if ac.Namespace == "" {
		activityName = ac.Activity
	} else {
		activityName = ac.Namespace + "/" + ac.Activity
	}
	return keyPrefix + activityName
}

// createResponse 生成返回的结果
func (ac *Activity) createResponse(keyPrefix string, actionFun ActionInterface, requestParams any, retData any) map[string]any {
	resultMap := make(map[string]any)

	paramMap := make(map[string]any)
	_ = conv.Unmarshal(requestParams, &paramMap)
	if len(paramMap) > 0 {
		resultMap = lo.Assign(resultMap, paramMap)
	}

	retMap := make(map[string]any)
	_ = conv.Unmarshal(retData, &retMap)
	if len(retMap) == 0 {
		// 不是map类型，所以这里需要保存返回值
		actionKey := ac.getResponseStoreKey(keyPrefix)
		retMap[actionKey] = retData
	}
	resultMap = lo.Assign(resultMap, retMap)

	if ac.Id != "" {
		newParam, err := conv.ConvertForType(actionFun.ActionMetaData().ArgumentType, requestParams)
		if err == nil {
			requestParams = newParam
		}
		idKey := ac.Id
		if ac.Control.returnKeyPrefix != "" {
			idKey = ac.Control.returnKeyPrefix + idKey
		}

		resultMap = lo.Assign(resultMap, map[string]any{
			idKey: map[string]any{
				Arguments: requestParams,
				Responses: retData,
			},
		})
	}
	return resultMap
}

// // executeWithRetry 带重试机制执行函数，至少需要执行一次
//
//	func (ac *Activity) executeWithRetry(fn ActionMethod, ctx context.Context, arguments any) (map[string]any, error) {
//		maxAttempts := ac.Control.RetryPolicy.MaxAttempts //这个是重试的次数
//		if maxAttempts <= 0 {
//			maxAttempts = 0
//		}
//		maxAttempts = maxAttempts + 1 // 最少执行一次
//
//		initialInterval := ac.Control.RetryPolicy.Interval
//		if initialInterval <= 0 {
//			initialInterval = 1
//		}
//
//		var lastErr error
//		for attempt := 1; attempt <= maxAttempts; attempt++ {
//			if retData, err := fn(ctx, arguments); err != nil {
//				lastErr = err
//				if attempt < maxAttempts {
//					// 指数退避重试（间隔翻倍）
//					backoff := initialInterval * time.Duration(1<<(attempt-1))
//					fmt.Printf("动作执行失败（尝试 %d/%d），%v后重试: %v\n", attempt, maxAttempts, backoff, err)
//					time.Sleep(backoff)
//				}
//			} else {
//				//fmt.Printf("action %s, ret: %s", ac.Activity, conv.String(retData))
//
//				return ac.createResponse(arguments, retData), nil // 成功执行
//			}
//		}
//		return nil, lastErr // 返回最后一次错误
//	}

func (ac *Activity) WithReturnKeyPrefix(keyPrefix string) {
	ac.Control.returnKeyPrefix = keyPrefix
}

// Execute 执行动作主逻辑：合并参数→执行依赖→执行主动作→合并结果
func (ac *Activity) Execute(ctx context.Context, args map[string]any) (map[string]any, error) {
	// 0、获取当前活动的所有参数
	inputParams := ac.makeInputMap(args)
	log.Print("activity start param:", conv.String(inputParams))

	execCtx := ctx
	if ac.Control.Timeout > 0 {
		var cancel context.CancelFunc
		execCtx, cancel = context.WithTimeout(ctx, time.Duration(ac.Control.Timeout)*time.Second)
		defer cancel()
	}

	if ac.Control.DelayDuration > 0 {
		select {
		case <-time.After(time.Duration(ac.Control.DelayDuration) * time.Second):
		case <-execCtx.Done():
			return inputParams, execCtx.Err()
		}
	} else if ac.Control.DelayDuration < 0 {
		_, err := goroutines.GoAsyncTimeout(execCtx, time.Duration(ac.Control.Timeout)*time.Second, func(ctx context.Context, paramsIn ...any) (map[string]any, error) {
			_, err := ac.execThisAction(execCtx, inputParams)
			if err != nil {
				return nil, err
			}
			return nil, nil
		})
		if err != nil {
			return inputParams, err
		}
		return inputParams, nil
	}
	return ac.execThisAction(execCtx, inputParams)
}

func (ac *Activity) execThisAction(execCtx context.Context, inputParams map[string]any) (map[string]any, error) {
	actionKey := ""
	paramKey := ""
	if ac.Control.CacheTime > 0 {
		actionKey = ac.getResponseStoreKey(ac.Control.returnKeyPrefix)
		paramKey = crypto.Md5(conv.String(inputParams))
		//是否有缓存
		actionResult, err := cache.NsGet[map[string]any](execCtx, activityCache, actionKey, paramKey)
		if err == nil {
			return actionResult, nil
		}
	}

	if ac.Control.When != "" {
		var checkBool bool
		var err error
		checkBool, inputParams, err = ac.execThisWhen(execCtx, ac.Control.returnKeyPrefix, inputParams)
		log.Print("execThisAction execThisWhen:", checkBool, conv.String(inputParams), err)
		if err != nil {
			return inputParams, fmt.Errorf("条件解析失败 when: %s error: %w, ", ac.Control.When, err)
		}
		if !checkBool {
			return inputParams, nil
		}
	}

	actionFun, err := GetAction(ac.Namespace, ac.Activity)
	if err != nil {
		return inputParams, err
	}

	retData, err := ac.executeByHookEvent(execCtx, LifecycleEventOnStart, inputParams)
	if err != nil {
		return inputParams, err
	}

	if len(retData) > 0 {
		inputParams = mergeNewArguments(inputParams, retData)
	}

	var actionFunParam any = inputParams
	if ac.InvokeArgument != "" {
		jsonTemplate := templates.NewJsonMapTemplate()
		newArgs, err := jsonTemplate.Replace(ac.InvokeArgument, inputParams)
		if err == nil {
			actionFunParam = newArgs
		}
	}

	execRetData, err := actionFun.Execute(execCtx, actionFunParam)
	resultMap := ac.createResponse(ac.Control.returnKeyPrefix, actionFun, actionFunParam, execRetData)

	log.Print("activity action return:", conv.String(resultMap), err)

	var onErr error

	retData, onErr = ac.executeByHookEvent(execCtx, LifecycleEventOnComplete, inputParams)
	if onErr == nil {
		if len(retData) > 0 {
			resultMap = mergeNewArguments(resultMap, retData)
		}
	}
	if err != nil {
		retData, onErr = ac.executeByHookEvent(execCtx, LifecycleEventOnError, inputParams)
		if onErr == nil {
			if len(retData) > 0 {
				resultMap = mergeNewArguments(resultMap, retData)
			}
		}
		return resultMap, err
	}

	// 需要缓存该执行对象
	if ac.Control.CacheTime > 0 {
		_, _ = cache.NsSet[map[string]any](execCtx, activityCache, actionKey, paramKey, resultMap, time.Duration(ac.Control.CacheTime)*time.Second)
	}

	retData, onErr = ac.executeByHookEvent(execCtx, LifecycleEventOnSuccess, inputParams)
	if onErr == nil {
		if len(retData) > 0 {
			resultMap = mergeNewArguments(resultMap, retData)
		}
	}
	resultMap = mergeNewArguments(resultMap, inputParams)
	return resultMap, nil

	//CacheTime     int         `yaml:"cache_time" json:"cache_time,omitempty"`         // 缓存时间，默认为秒
	//RetryPolicy   RetryPolicy `yaml:"retry_policy" json:"retry_policy,omitempty"`     // 重试策略
	//OnError       OnErrorType `yaml:"onerror" json:"onerror,omitempty"`               // 如果出现执行错误了，是直接跳出，还是继续执行
	//OnExit        OnExitType  `yaml:"onexit" json:"onexit,omitempty"`                 // 是否执行完当前的Activity后，就直接返回，后续的则子流程

	//
	//
	//// 2. 执行依赖动作并合并结果
	//depParams, err := ac.exeDependsOn(execCtx, inputParams)
	//if err != nil {
	//	return inputParams, fmt.Errorf("依赖执行失败: %w", err)
	//}
	//
	//// 3. 合并生成执行参数
	//var actionParam any = depParams
	//if ac.Arguments != "" {
	//	actionParam, err = replaceAllByBindings(ac.Arguments, depParams)
	//	if err != nil {
	//		return inputParams, fmt.Errorf("参数替换失败: %w", err)
	//	}
	//}
	//
	//// 4. 执行主动作
	//execOneAction := func(ctx context.Context, param any) (any, error) {
	//	actionKey := getActionKey(ac.Namespace, ac.Activity)
	//	actIns, err := GetAction(ac.Namespace, ac.Activity)
	//	if err != nil {
	//		return nil, fmt.Errorf("获取动作实例失败: %w", err)
	//	}
	//
	//	paramKey := ""
	//
	//	if ac.Cached {
	//		//是否有缓存
	//		paramKey = crypto.Md5(conv.String(param))
	//		actionResult, err := cache.NsGet[any](ctx, activityCache, actionKey, paramKey)
	//		if err == nil {
	//			return actionResult, nil
	//		}
	//	}
	//
	//	var actionResult any
	//	var execErr error
	//	if ac.Hooks != nil {
	//		actionResult, execErr = ac.Hooks.Execute(execCtx, actIns, param)
	//	} else {
	//		actionResult, execErr = actIns.ActionExecute(ctx, param)
	//	}
	//
	//	if execErr != nil {
	//		return nil, fmt.Errorf("主动作执行失败: %w", execErr)
	//	}
	//
	//	// 需要缓存该执行对象
	//	if ac.Cached && paramKey != "" {
	//		_, _ = cache.NsSet[any](ctx, activityCache, actionKey, paramKey, actionResult, activityCacheTime)
	//	}
	//
	//	return actionResult, nil
	//}
	//retData, err := ac.executeWithRetry(execOneAction, execCtx, actionParam)
	//
	//if err != nil {
	//	return depParams, fmt.Errorf("合并结果失败: %w", err)
	//}
	//
	////将所有参数合并进所有的对象中
	//overrideParams := []map[string]any{inputParams, depParams, args, retData}
	//if len(ac.Responses) > 0 {
	//	acResponses, err := replaceAllByBindings(ac.Responses, overrideParams...)
	//	if err != nil {
	//		return nil, fmt.Errorf("参数替换失败1: %w", err)
	//	}
	//
	//	acResponseMap := createMap(acResponses)
	//	newRetData := jsonPathReplace(retData, acResponseMap, overridePolicyForce)
	//	// args 初始参数  depParams 合并depends以后的参数  retData 执行后返回的结果
	//	actionReturn, err := replaceAllByBindings(&newRetData, overrideParams...)
	//	if err != nil {
	//		return nil, fmt.Errorf("参数替换失败2: %w", err)
	//	}
	//	actionReturnStr := conv.String(actionReturn)
	//	// 将变量重新替换为真实值
	//	tmp := templates.NewTemplate(actionReturnStr)
	//	actionReturnStr = tmp.Replace(actionReturn)
	//
	//	actionReturnMap := make(map[string]any)
	//	_ = conv.Unmarshal(actionReturnStr, &actionReturnMap)
	//	allParam := lo.Assign(overrideParams...)
	//	return lo.Assign(allParam, actionReturnMap), nil
	//}

	//return lo.Assign(overrideParams...), nil
}
func (ac *Activity) execThisWhen(execCtx context.Context, returnKeyPrefix string, inputParams map[string]any) (bool, map[string]any, error) {
	if len(ac.Control.WhenDepends) > 0 {
		var retErr error
		lo.ForEachWhile(ac.Control.WhenDepends, func(item *Activity, index int) bool {
			item.WithReturnKeyPrefix(returnKeyPrefix)
			oneReturn, err := item.Execute(execCtx, inputParams)
			if err != nil {
				retErr = err
				return false
			}
			retMap := ac.makeInputMap(oneReturn)
			inputParams = mergeNewArguments(inputParams, retMap)
			return true
		})
		if retErr != nil {
			return false, inputParams, retErr
		}
	}

	jsonTemplate := templates.NewJsonMapTemplate()
	newWhen, err := jsonTemplate.Replace(ac.Control.When, inputParams)
	if err != nil {
		return false, inputParams, fmt.Errorf("条件: %s", ac.Control.When)
	}
	ruleEngine := ruleengine.NewEngineLogic()
	runStringArg := conv.KeyListFromMap(inputParams)
	newWhenString := conv.String(newWhen)
	checkResult, err := ruleEngine.EvaluateString(newWhenString, runStringArg)
	if err != nil {
		return false, inputParams, fmt.Errorf("条件解析失败: %w, RunString: %s", err, newWhenString)
	}
	resultBool, err := conv.Convert[bool](checkResult)
	if err != nil {
		return false, inputParams, fmt.Errorf("条件解析返回不是bool: %s, %w", newWhenString, err)
	}
	return resultBool, inputParams, nil
}

// // exeDependsOn 执行依赖的前置动作并合并结果
//
//	func (ac *Activity) exeDependsOn(ctx context.Context, inputParams map[string]any) (map[string]any, error) {
//		switch depType := ac.DependsOn.(type) {
//		case []ActivityMetadata:
//			// 新逻辑：处理名称列表
//			return ac.executeDependsByName(ctx, inputParams, depType)
//		case Sequence:
//			// 旧逻辑：处理原有Sequence
//			return depType.Execute(ctx, inputParams)
//		case nil:
//			return inputParams, nil
//		default:
//			return nil, fmt.Errorf("不支持的依赖类型：%T", depType)
//		}
//	}
//
//	func (ac *Activity) executeDependsByName(ctx context.Context, inputParams map[string]any, deptNames []ActivityMetadata) (map[string]any, error) {
//		if len(deptNames) == 0 {
//			return inputParams, nil
//		}
//
//		mergedParams := cloneMap(inputParams)
//
//		return mergedParams, nil
//	}

func (ac *Activity) execWithControl(arguments map[string]any) map[string]any {
	return nil
}
func (ac *Activity) makeInputMap(arguments map[string]any) map[string]any {
	args := cloneMap(arguments)

	//2、将是自己id的参数覆盖进来
	if ac.Id != "" {
		if oneParam, ok := args[ac.Id]; ok {
			if oneParamMap, ok1 := oneParam.(map[string]any); ok1 {
				for k, v := range oneParamMap {
					args[k] = v
				}
			}
		}
	}

	// 本身的参数列表是否包含
	//3、activity中自定义进行覆盖，主要是将前面流程的参数和返回值加到里面
	args = ac.mergeArguments(args)

	return args
}

// ExecuteByHookEvent 检查控制条件是否满足（简化实现，实际可集成表达式引擎）
func (ac *Activity) executeByHookEvent(ctx context.Context, event LifecycleEvent, args map[string]any) (map[string]any, error) {
	if len(ac.Hooks) == 0 {
		return nil, nil
	}
	if oneExec, ok := ac.Hooks[event]; ok {
		return oneExec.Execute(ctx, args)
	}
	return nil, nil
}

type (
	Statement struct {
		Activity       *Activity  `yaml:"activity" json:"activity,omitempty"`               // 单个活动
		Sequence       Sequence   `yaml:"sequence" json:"sequence,omitempty"`               // 串行情况
		Parallel       Parallel   `yaml:"parallel" json:"parallel,omitempty"`               // 并发情况
		ExecutionOrder []SortType `yaml:"execution_order" json:"execution_order,omitempty"` // 执行顺序
	}
)
