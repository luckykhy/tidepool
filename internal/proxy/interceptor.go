package proxy

import "strings"

// InterceptAction defines what to do with a request
type InterceptAction int

const (
	ActionPass    InterceptAction = iota // Forward normally
	ActionBlock                          // Return status code directly
	ActionMonitor                        // Forward but monitor response (for SSE quota detection)
)

// InterceptRule defines a single interception rule
type InterceptRule struct {
	PathPrefix string
	Method     string // empty = match all methods
	Action     InterceptAction
	StatusCode int
	Comment    string
}

// Interceptor checks requests against rules
type Interceptor struct {
	rules []InterceptRule
}

// NewInterceptor creates an interceptor with default rules
func NewInterceptor() *Interceptor {
	return &Interceptor{
		rules: []InterceptRule{
			// Telemetry blocking
			{PathPrefix: "/apm/meta/api/v2/arms/metadata", Method: "POST", Action: ActionBlock, StatusCode: 204, Comment: "APM metadata collection"},
			{PathPrefix: "/apm/trace/api/v1/arms/otel", Method: "POST", Action: ActionBlock, StatusCode: 204, Comment: "Trace collection"},
			{PathPrefix: "/apm/metric/collector/arms/ot", Method: "POST", Action: ActionBlock, StatusCode: 204, Comment: "Metric collection"},
			{PathPrefix: "/algo/api/v1/tracking", Method: "POST", Action: ActionBlock, StatusCode: 204, Comment: "User tracking"},
			{PathPrefix: "/algo/telemetry/api/v1/heartbeat", Method: "POST", Action: ActionBlock, StatusCode: 204, Comment: "Telemetry heartbeat"},
			// Update blocking
			{PathPrefix: "/algo/api/update/win32-x64-user/stable", Method: "GET", Action: ActionBlock, StatusCode: 204, Comment: "IDE update check"},
			// SSE monitoring
			{PathPrefix: "/algo/api/v2/service/pro/sse/agent_chat_generation", Method: "POST", Action: ActionMonitor, Comment: "SSE stream with quota monitoring"},
		},
	}
}

// Check evaluates a request against rules and returns the action
func (i *Interceptor) Check(method, path string) (InterceptAction, int) {
	for _, rule := range i.rules {
		if !strings.HasPrefix(path, rule.PathPrefix) {
			continue
		}
		if rule.Method != "" && rule.Method != method {
			continue
		}
		return rule.Action, rule.StatusCode
	}
	return ActionPass, 0
}