package workflow

const (
	OnErrorIgnore OnErrorType = "ignore" //遇到错误时，忽略错误，继续执行，比如打日志，或者是发消息，错误就错误了
	OnExitExit    OnExitType  = "exit"
)

type (
	LifecycleEvent string
	LifecycleHooks map[LifecycleEvent]*Activity
)

const (
	LifecycleEventOnStart    LifecycleEvent = "start"
	LifecycleEventOnComplete LifecycleEvent = "complete"
	LifecycleEventOnSuccess  LifecycleEvent = "success"
	LifecycleEventOnError    LifecycleEvent = "error"
	//LifecycleEventOnTimeout  LifecycleEvent = "timeout"
)

type (
	SortType    string
	OnExitType  string
	OnErrorType string

	RetryPolicy struct {
		MaxAttempts int `yaml:"max_attempts" json:"max_attempts"` // 最大尝试次数
		Interval    int `yaml:"interval" json:"interval"`         // 重试间隔时间，秒
	}
)

type (
	Control struct {
		When        string      `yaml:"when" json:"when,omitempty"`                 // 执行的前提条件
		WhenDepends []*Activity `yaml:"when_depends" json:"when_depends,omitempty"` // 新增依赖声明，主要是针对When中包含的依赖
		Timeout     int         `yaml:"timeout" json:"timeout,omitempty"`           // 秒
		CacheTime   int         `yaml:"cache_time" json:"cache_time,omitempty"`     // 缓存时间，默认为秒
		//RetryPolicy   RetryPolicy `yaml:"retry_policy" json:"retry_policy,omitempty"`     // 重试策略
		returnKeyPrefix string
		OnError         OnErrorType `yaml:"onerror" json:"onerror,omitempty"`               // 如果出现执行错误了，是直接跳出，还是继续执行
		OnExit          OnExitType  `yaml:"onexit" json:"onexit,omitempty"`                 // 是否执行完当前的Activity后，就直接返回，后续的则子流程
		DelayDuration   int         `yaml:"delay_duration" json:"delay_duration,omitempty"` // 延时多长时间执行 ==0 立即执行，> 0 延时执行，<0 异步执行
	}
)

const (
	SortTypeActivity SortType = "activity"
	SortTypeSequence SortType = "sequence"
	SortTypeParallel SortType = "parallel"
)
