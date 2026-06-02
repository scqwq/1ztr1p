package constants

import "net/http"

type ErrCode int

const (
	CodeSuccess ErrCode = 0

	CodeUnknown                 ErrCode = 10000
	CodeRequestFailed           ErrCode = 10001
	CodeResourceNotFound        ErrCode = 10002
	CodeMethodNotAllowed        ErrCode = 10003
	CodeContentTypeNotSupported ErrCode = 10004
	CodeTooManyRequests         ErrCode = 10005
	CodeOperationTimeout        ErrCode = 10006

	CodeUnauthorized              ErrCode = 20000
	CodeInvalidToken              ErrCode = 20001
	CodeTokenExpired              ErrCode = 20002
	CodePermissionDenied          ErrCode = 20003
	CodeInvalidUsernameOrPassword ErrCode = 20004
	CodeAccountDisabled           ErrCode = 20005
	CodeUserNotFound              ErrCode = 20006

	CodeInvalidRequestParameter    ErrCode = 30000
	CodeMissingRequiredParameter   ErrCode = 30001
	CodeInvalidParameterFormat     ErrCode = 30002
	CodeInvalidJSONBody            ErrCode = 30003
	CodeInvalidUUID                ErrCode = 30004
	CodeInvalidPaginationParameter ErrCode = 30005
	CodeInvalidTimeRange           ErrCode = 30006

	CodeBusinessError              ErrCode = 40000
	CodeConversationNotFound       ErrCode = 40001
	CodeConversationAccessDenied   ErrCode = 40002
	CodeMessageNotFound            ErrCode = 40003
	CodeMessageContentEmpty        ErrCode = 40004
	CodeConversationAlreadyDeleted ErrCode = 40005
	CodeConversationTitleTooLong   ErrCode = 40006
	CodeUnsupportedMessageType     ErrCode = 40007
	CodeToolCallNotFound           ErrCode = 40008
	CodeAgentResponseFailed        ErrCode = 40009
	CodeAgentBusy                  ErrCode = 40010

	CodeInternalServerError  ErrCode = 50000
	CodeDatabaseError        ErrCode = 50001
	CodeDatabaseQueryFailed  ErrCode = 50002
	CodeDatabaseInsertFailed ErrCode = 50003
	CodeDatabaseUpdateFailed ErrCode = 50004

	CodeThirdPartyServiceError ErrCode = 60000
	CodeLLMServiceError        ErrCode = 60001
	CodeLLMServiceTimeout      ErrCode = 60002
)

type errCodeMetadata struct {
	message string
	status  int
}

type ErrCodeCatalog struct {
	Version    string            `json:"version"`
	UpdatedAt  string            `json:"updated_at"`
	Total      int               `json:"total"`
	Categories []ErrCodeCategory `json:"categories"`
}

type ErrCodeCategory struct {
	CodeRange   string        `json:"code_range"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	ErrCodes    []ErrCodeItem `json:"errcodes"`
}

type ErrCodeItem struct {
	ErrCode     ErrCode `json:"errcode"`
	ErrMsg      string  `json:"errmsg"`
	Description string  `json:"description"`
	HTTPStatus  int     `json:"http_status"`
}

var errCodeMetadataByCode = map[ErrCode]errCodeMetadata{
	CodeSuccess: {message: "success", status: http.StatusOK},

	CodeUnknown:                 {message: "unknown error", status: http.StatusInternalServerError},
	CodeRequestFailed:           {message: "request failed", status: http.StatusBadRequest},
	CodeResourceNotFound:        {message: "resource not found", status: http.StatusNotFound},
	CodeMethodNotAllowed:        {message: "method not allowed", status: http.StatusMethodNotAllowed},
	CodeContentTypeNotSupported: {message: "content type not supported", status: http.StatusUnsupportedMediaType},
	CodeTooManyRequests:         {message: "too many requests", status: http.StatusTooManyRequests},
	CodeOperationTimeout:        {message: "operation timeout", status: http.StatusGatewayTimeout},

	CodeUnauthorized:              {message: "unauthorized", status: http.StatusUnauthorized},
	CodeInvalidToken:              {message: "invalid token", status: http.StatusUnauthorized},
	CodeTokenExpired:              {message: "token expired", status: http.StatusUnauthorized},
	CodePermissionDenied:          {message: "permission denied", status: http.StatusForbidden},
	CodeInvalidUsernameOrPassword: {message: "invalid username or password", status: http.StatusUnauthorized},
	CodeAccountDisabled:           {message: "account disabled", status: http.StatusForbidden},
	CodeUserNotFound:              {message: "user not found", status: http.StatusNotFound},

	CodeInvalidRequestParameter:    {message: "invalid request parameter", status: http.StatusBadRequest},
	CodeMissingRequiredParameter:   {message: "missing required parameter", status: http.StatusBadRequest},
	CodeInvalidParameterFormat:     {message: "invalid parameter format", status: http.StatusBadRequest},
	CodeInvalidJSONBody:            {message: "invalid json body", status: http.StatusBadRequest},
	CodeInvalidUUID:                {message: "invalid uuid", status: http.StatusBadRequest},
	CodeInvalidPaginationParameter: {message: "invalid pagination parameter", status: http.StatusBadRequest},
	CodeInvalidTimeRange:           {message: "invalid time range", status: http.StatusBadRequest},

	CodeBusinessError:              {message: "business error", status: http.StatusBadRequest},
	CodeConversationNotFound:       {message: "conversation not found", status: http.StatusNotFound},
	CodeConversationAccessDenied:   {message: "conversation access denied", status: http.StatusForbidden},
	CodeMessageNotFound:            {message: "message not found", status: http.StatusNotFound},
	CodeMessageContentEmpty:        {message: "message content is empty", status: http.StatusBadRequest},
	CodeConversationAlreadyDeleted: {message: "conversation already deleted", status: http.StatusGone},
	CodeConversationTitleTooLong:   {message: "conversation title too long", status: http.StatusBadRequest},
	CodeUnsupportedMessageType:     {message: "unsupported message type", status: http.StatusBadRequest},
	CodeToolCallNotFound:           {message: "tool call not found", status: http.StatusNotFound},
	CodeAgentResponseFailed:        {message: "agent response failed", status: http.StatusInternalServerError},
	CodeAgentBusy:                  {message: "agent is busy", status: http.StatusConflict},

	CodeInternalServerError:  {message: "internal server error", status: http.StatusInternalServerError},
	CodeDatabaseError:        {message: "database error", status: http.StatusInternalServerError},
	CodeDatabaseQueryFailed:  {message: "database query failed", status: http.StatusInternalServerError},
	CodeDatabaseInsertFailed: {message: "database insert failed", status: http.StatusInternalServerError},
	CodeDatabaseUpdateFailed: {message: "database update failed", status: http.StatusInternalServerError},

	CodeThirdPartyServiceError: {message: "third party service error", status: http.StatusBadGateway},
	CodeLLMServiceError:        {message: "llm service error", status: http.StatusBadGateway},
	CodeLLMServiceTimeout:      {message: "llm service timeout", status: http.StatusGatewayTimeout},
}

var errCodeCategories = []ErrCodeCategory{
	{
		CodeRange:   "0",
		Name:        "success",
		Description: "成功响应",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeSuccess, ErrMsg: "success", Description: "请求成功", HTTPStatus: http.StatusOK},
		},
	},
	{
		CodeRange:   "10000-19999",
		Name:        "common_error",
		Description: "通用错误",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeUnknown, ErrMsg: "unknown error", Description: "未知错误", HTTPStatus: http.StatusInternalServerError},
			{ErrCode: CodeRequestFailed, ErrMsg: "request failed", Description: "请求失败", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeResourceNotFound, ErrMsg: "resource not found", Description: "资源不存在", HTTPStatus: http.StatusNotFound},
			{ErrCode: CodeMethodNotAllowed, ErrMsg: "method not allowed", Description: "请求方法不允许", HTTPStatus: http.StatusMethodNotAllowed},
			{ErrCode: CodeContentTypeNotSupported, ErrMsg: "content type not supported", Description: "Content-Type 不支持", HTTPStatus: http.StatusUnsupportedMediaType},
			{ErrCode: CodeTooManyRequests, ErrMsg: "too many requests", Description: "请求过于频繁", HTTPStatus: http.StatusTooManyRequests},
			{ErrCode: CodeOperationTimeout, ErrMsg: "operation timeout", Description: "操作超时", HTTPStatus: http.StatusGatewayTimeout},
		},
	},
	{
		CodeRange:   "20000-29999",
		Name:        "auth_error",
		Description: "认证与权限错误",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeUnauthorized, ErrMsg: "unauthorized", Description: "未登录或未认证", HTTPStatus: http.StatusUnauthorized},
			{ErrCode: CodeInvalidToken, ErrMsg: "invalid token", Description: "Token 无效", HTTPStatus: http.StatusUnauthorized},
			{ErrCode: CodeTokenExpired, ErrMsg: "token expired", Description: "Token 已过期", HTTPStatus: http.StatusUnauthorized},
			{ErrCode: CodePermissionDenied, ErrMsg: "permission denied", Description: "没有访问权限", HTTPStatus: http.StatusForbidden},
			{ErrCode: CodeInvalidUsernameOrPassword, ErrMsg: "invalid username or password", Description: "用户名或密码错误", HTTPStatus: http.StatusUnauthorized},
			{ErrCode: CodeAccountDisabled, ErrMsg: "account disabled", Description: "账号已被禁用", HTTPStatus: http.StatusForbidden},
			{ErrCode: CodeUserNotFound, ErrMsg: "user not found", Description: "用户不存在", HTTPStatus: http.StatusNotFound},
		},
	},
	{
		CodeRange:   "30000-39999",
		Name:        "parameter_error",
		Description: "请求参数错误",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeInvalidRequestParameter, ErrMsg: "invalid request parameter", Description: "请求参数错误", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeMissingRequiredParameter, ErrMsg: "missing required parameter", Description: "缺少必要参数", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeInvalidParameterFormat, ErrMsg: "invalid parameter format", Description: "参数格式错误", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeInvalidJSONBody, ErrMsg: "invalid json body", Description: "JSON 请求体格式错误", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeInvalidUUID, ErrMsg: "invalid uuid", Description: "UUID 格式错误", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeInvalidPaginationParameter, ErrMsg: "invalid pagination parameter", Description: "分页参数错误", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeInvalidTimeRange, ErrMsg: "invalid time range", Description: "时间范围错误", HTTPStatus: http.StatusBadRequest},
		},
	},
	{
		CodeRange:   "40000-49999",
		Name:        "business_error",
		Description: "业务错误",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeBusinessError, ErrMsg: "business error", Description: "通用业务错误", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeConversationNotFound, ErrMsg: "conversation not found", Description: "对话不存在", HTTPStatus: http.StatusNotFound},
			{ErrCode: CodeConversationAccessDenied, ErrMsg: "conversation access denied", Description: "无权访问该对话", HTTPStatus: http.StatusForbidden},
			{ErrCode: CodeMessageNotFound, ErrMsg: "message not found", Description: "消息不存在", HTTPStatus: http.StatusNotFound},
			{ErrCode: CodeMessageContentEmpty, ErrMsg: "message content is empty", Description: "消息内容为空", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeConversationAlreadyDeleted, ErrMsg: "conversation already deleted", Description: "对话已被删除", HTTPStatus: http.StatusGone},
			{ErrCode: CodeConversationTitleTooLong, ErrMsg: "conversation title too long", Description: "对话标题过长", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeUnsupportedMessageType, ErrMsg: "unsupported message type", Description: "不支持的消息类型", HTTPStatus: http.StatusBadRequest},
			{ErrCode: CodeToolCallNotFound, ErrMsg: "tool call not found", Description: "工具调用记录不存在", HTTPStatus: http.StatusNotFound},
			{ErrCode: CodeAgentResponseFailed, ErrMsg: "agent response failed", Description: "Agent 响应失败", HTTPStatus: http.StatusInternalServerError},
			{ErrCode: CodeAgentBusy, ErrMsg: "agent is busy", Description: "Agent 当前正忙", HTTPStatus: http.StatusConflict},
		},
	},
	{
		CodeRange:   "50000-59999",
		Name:        "server_error",
		Description: "服务端内部错误",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeInternalServerError, ErrMsg: "internal server error", Description: "服务端内部错误", HTTPStatus: http.StatusInternalServerError},
			{ErrCode: CodeDatabaseError, ErrMsg: "database error", Description: "数据库错误", HTTPStatus: http.StatusInternalServerError},
			{ErrCode: CodeDatabaseQueryFailed, ErrMsg: "database query failed", Description: "数据库查询失败", HTTPStatus: http.StatusInternalServerError},
			{ErrCode: CodeDatabaseInsertFailed, ErrMsg: "database insert failed", Description: "数据库插入失败", HTTPStatus: http.StatusInternalServerError},
			{ErrCode: CodeDatabaseUpdateFailed, ErrMsg: "database update failed", Description: "数据库更新失败", HTTPStatus: http.StatusInternalServerError},
		},
	},
	{
		CodeRange:   "60000-69999",
		Name:        "third_party_error",
		Description: "第三方服务错误",
		ErrCodes: []ErrCodeItem{
			{ErrCode: CodeThirdPartyServiceError, ErrMsg: "third party service error", Description: "第三方服务错误", HTTPStatus: http.StatusBadGateway},
			{ErrCode: CodeLLMServiceError, ErrMsg: "llm service error", Description: "大模型服务错误", HTTPStatus: http.StatusBadGateway},
			{ErrCode: CodeLLMServiceTimeout, ErrMsg: "llm service timeout", Description: "大模型服务超时", HTTPStatus: http.StatusGatewayTimeout},
		},
	},
}

func ErrCodeCatalogData() ErrCodeCatalog {
	return ErrCodeCatalog{
		Version:    "1.0.0",
		UpdatedAt:  "2026-05-21T10:30:00+08:00",
		Total:      errCodeTotal(),
		Categories: errCodeCategories,
	}
}

func errCodeTotal() int {
	total := 0
	for _, category := range errCodeCategories {
		total += len(category.ErrCodes)
	}
	return total
}

func ErrCodeMessage(code ErrCode) string {
	meta, ok := errCodeMetadataByCode[code]
	if !ok {
		return errCodeMetadataByCode[CodeUnknown].message
	}
	return meta.message
}

func ErrCodeHTTPStatus(code ErrCode) int {
	meta, ok := errCodeMetadataByCode[code]
	if !ok {
		return errCodeMetadataByCode[CodeUnknown].status
	}
	return meta.status
}
