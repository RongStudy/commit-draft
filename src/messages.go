package main

import "strings"

type locale int

const (
	simplifiedChinese locale = iota
	traditionalChinese
	english
)

type messageText [3]string

func (l locale) text(msg messageText) string {
	return msg[l]
}

func localeFor(language string) locale {
	tag := strings.ToLower(strings.TrimSpace(language))
	tag = strings.ReplaceAll(tag, "_", "-")
	switch tag {
	case "", "chinese", "simplified chinese", "简体中文", "简体", "中文":
		return simplifiedChinese
	case "traditional chinese", "繁體中文", "繁体中文", "繁體", "繁体":
		return traditionalChinese
	}
	base, rest, _ := strings.Cut(tag, "-")
	if base != "zh" {
		return english
	}
	variant, _, _ := strings.Cut(rest, "-")
	switch variant {
	case "hant", "tw", "hk", "mo":
		return traditionalChinese
	default:
		return simplifiedChinese
	}
}

var (
	msgUsage             = messageText{"用法", "用法", "Usage"}
	msgRepoFlag          = messageText{"Git 仓库路径", "Git 儲存庫路徑", "Path to the Git repository"}
	msgLanguageFlag      = messageText{"覆盖输出语言，例如 zh-CN、zh-TW 或 en", "覆寫輸出語言，例如 zh-CN、zh-TW 或 en", "Override the output language, for example zh-CN, zh-TW, or en"}
	msgConfigFlag        = messageText{"指定配置文件路径", "指定設定檔路徑", "Path to the configuration file"}
	msgPrintFlag         = messageText{"将提交文案输出到终端", "將提交訊息輸出至終端機", "Print the commit message to the terminal"}
	msgHelpFlag          = messageText{"显示帮助", "顯示說明", "Show help"}
	msgInvalidFlags      = messageText{"命令行参数有误：%w", "命令列參數有誤：%w", "Invalid command-line arguments: %w"}
	msgRepoArgument      = messageText{"请使用 --repo 指定仓库路径", "請使用 --repo 指定儲存庫路徑", "Use --repo to specify the repository path"}
	msgExecutable        = messageText{"无法定位可执行文件：%w", "無法找到執行檔：%w", "Could not locate the executable: %w"}
	msgInvalidLanguage   = messageText{"请填写单行文案语言，例如 zh-CN 或 English", "請填寫單行的提交訊息語言，例如 zh-TW 或 English", "Set the language on a single line, for example en or English"}
	msgTruncatedDiff     = messageText{"暂存改动较大，此次根据变更统计和部分补丁生成。", "暫存的變更較大，將依據變更統計與部分差異產生提交訊息。", "The staged diff is large. The draft will use the change summary and part of the patch."}
	msgClipboardFailed   = messageText{"复制到剪贴板失败：%w", "無法複製到剪貼簿：%w", "Could not copy to the clipboard: %w"}
	msgOutputFailed      = messageText{"输出文案失败：%w", "無法輸出提交訊息：%w", "Could not print the commit message: %w"}
	msgClipboardFallback = messageText{"复制到剪贴板失败，可手动复制上方文案：%w", "無法複製到剪貼簿，可手動複製上方的提交訊息：%w", "Could not copy to the clipboard. Copy the commit message above manually: %w"}
	msgClipboardSuccess  = messageText{"文案已复制到剪贴板。", "提交訊息已複製到剪貼簿。", "Commit message copied to the clipboard."}

	msgConfigRead    = messageText{"无法读取配置文件 %q：%w", "無法讀取設定檔 %q：%w", "Could not read configuration file %q: %w"}
	msgConfigJSON    = messageText{"配置文件 JSON 有误：%w", "設定檔的 JSON 格式有誤：%w", "Invalid JSON in the configuration file: %w"}
	msgConfigObject  = messageText{"配置文件应只包含一个 JSON 对象", "設定檔只能包含一個 JSON 物件", "The configuration file must contain exactly one JSON object"}
	msgConfigModel   = messageText{"请在 config.json 的 model 中填写服务商提供的模型 ID", "請在 config.json 的 model 填入服務商提供的模型 ID", "Set model in config.json to the model ID from your provider"}
	msgConfigAPIType = messageText{"api_type 可选 responses、chat_completions 或 anthropic_messages", "api_type 可填 responses、chat_completions 或 anthropic_messages", "api_type must be responses, chat_completions, or anthropic_messages"}
	msgConfigStream  = messageText{"stream: true 仅支持 responses 接口", "stream: true 僅支援 responses 介面", "stream: true is supported only with the Responses API"}
	msgConfigURL     = messageText{"api_url 应为完整的 HTTP 或 HTTPS 请求地址", "api_url 必須是完整的 HTTP 或 HTTPS 請求網址", "api_url must be a full HTTP or HTTPS endpoint URL"}
	msgConfigAuth    = messageText{"auth_type 可选 bearer 或 x-api-key", "auth_type 可填 bearer 或 x-api-key", "auth_type must be bearer or x-api-key"}
	msgConfigKeyEnv  = messageText{"当前进程中未读到环境变量 %q", "目前的程序無法讀取環境變數 %q", "Environment variable %q is not set or is empty"}
	msgConfigKey     = messageText{"API Key 应为单行文本", "API 金鑰必須是單行文字", "The API key must be a single line"}

	msgGitTimeout = messageText{"读取暂存改动超时", "讀取暫存變更逾時", "Timed out reading staged changes"}
	msgGitDetail  = messageText{"读取暂存改动失败：%s", "無法讀取暫存變更：%s", "Could not read staged changes: %s"}
	msgGitError   = messageText{"读取暂存改动失败：%w", "無法讀取暫存變更：%w", "Could not read staged changes: %w"}
	msgGitEmpty   = messageText{"没有已暂存的改动，请暂存文件后重试", "沒有已暫存的變更，請暫存檔案後再試一次", "No staged changes. Stage the files you want to commit and try again"}
	msgGitPath    = messageText{"git_path 应填写 Git 可执行文件的绝对路径", "git_path 必須是 Git 執行檔的絕對路徑", "git_path must be the absolute path to the Git executable"}
	msgGitMissing = messageText{"找不到 Git，请在 config.json 的 git_path 中填写 Git 可执行文件路径", "找不到 Git，請在 config.json 的 git_path 填入 Git 執行檔路徑", "Git was not found. Set git_path in config.json to the Git executable"}

	msgPromptFallback   = messageText{"警告：自定义提示词 %q %s，已使用内置提示词。", "警告：自訂提示詞 %q %s，已改用內建提示詞。", "Warning: Custom prompt %q %s. Using the built-in prompt."}
	msgPromptMissing    = messageText{"不存在", "不存在", "does not exist"}
	msgPromptUnreadable = messageText{"无法读取", "無法讀取", "could not be read"}
	msgPromptEncoding   = messageText{"不是有效的 UTF-8 文本", "不是有效的 UTF-8 文字", "is not valid UTF-8"}
	msgPromptEmpty      = messageText{"内容为空", "內容為空", "is empty"}
	msgHTTPWarning      = messageText{"警告：API 使用 HTTP 明文连接，API Key 和暂存差异可能被截获。请仅在可信网络使用 HTTP。", "警告：API 使用未加密的 HTTP，API 金鑰和暫存差異可能遭到截取。請只在可信任的網路使用 HTTP。", "Warning: The API uses unencrypted HTTP. The API key and staged diff could be intercepted. Use HTTP only on trusted networks."}
	msgPrepareRequest   = messageText{"无法准备 API 请求：%w", "無法準備 API 請求：%w", "Could not prepare the API request: %w"}
	msgCreateRequest    = messageText{"无法创建 API 请求，请检查 api_url", "無法建立 API 請求，請檢查 api_url", "Could not create the API request. Check api_url"}
	msgAPITimeout       = messageText{"API 请求超时", "API 請求逾時", "The API request timed out"}
	msgAPIConnection    = messageText{"无法连接 API，请检查 api_url 和网络", "無法連線至 API，請檢查 api_url 與網路", "Could not connect to the API. Check api_url and your network connection"}
	msgAPIHTML          = messageText{"API 返回了 HTML 页面，请检查 api_url 是否填写了完整的接口地址", "API 傳回 HTML 頁面，請確認 api_url 是完整的端點網址", "The API returned an HTML page. Check that api_url is the full endpoint URL"}
	msgAPIRead          = messageText{"读取 API 响应失败", "無法讀取 API 回應", "Could not read the API response"}
	msgAPITooLarge      = messageText{"API 响应过大", "API 回應過大", "The API response is too large"}
	msgAPIEmpty         = messageText{"API 返回了空响应", "API 傳回空白回應", "The API returned an empty response"}
	msgAPIFormat        = messageText{"API 响应格式有误，请检查 api_type 和 api_url", "API 回應格式有誤，請檢查 api_type 與 api_url", "Invalid API response format. Check api_type and api_url"}
	msgAPIErrorSummary  = messageText{"API 返回错误。%s", "API 傳回錯誤。%s", "The API returned an error. %s"}
	msgAPIError         = messageText{"API 返回错误，请检查模型和 reasoning_effort 配置", "API 傳回錯誤，請檢查模型與 reasoning_effort 設定", "The API returned an error. Check the model and reasoning_effort settings"}
	msgAPIIncomplete    = messageText{"API 未生成完整文案", "API 未產生完整的提交訊息", "The API did not generate a complete commit message"}
	msgAPIMissingDiff   = messageText{"API 未根据暂存改动生成提交文案", "API 未依據暫存變更產生提交訊息", "The API did not draft a commit message from the staged changes"}
	msgAPINoMessage     = messageText{"API 未返回可用的提交文案", "API 未傳回可用的提交訊息", "The API returned no usable commit message"}

	msgHTTPStatus       = messageText{"API 返回 HTTP %d。%s", "API 傳回 HTTP %d。%s", "The API returned HTTP %d. %s"}
	msgQuota            = messageText{"账户额度不足或已达到用量上限。", "帳戶額度不足或已達用量上限。", "The account has insufficient quota or has reached its usage limit."}
	msgRateLimit        = messageText{"请求频率或令牌用量超出服务商限制。", "請求頻率或權杖用量超出服務商限制。", "The provider's request or token rate limit was exceeded."}
	msgModelNotFound    = messageText{"模型不存在或当前账号无权使用。", "模型不存在，或目前帳戶無權使用。", "The model does not exist or this account cannot access it."}
	msgPermission       = messageText{"当前凭据没有访问该接口或模型的权限。", "目前的憑證無權存取該介面或模型。", "The current credentials cannot access this endpoint or model."}
	msgAuthError        = messageText{"服务商拒绝了当前 API 凭据。", "服務商拒絕了目前的 API 憑證。", "The provider rejected the current API credentials."}
	msgUnsupportedParam = messageText{"所选接口或模型不支持此请求中的参数或参数值。", "選取的介面或模型不支援此請求中的參數或參數值。", "The endpoint or model does not support a parameter or value in the request."}
	msgContextLimit     = messageText{"请求超过模型的上下文长度限制。", "請求超過模型的上下文長度限制。", "The request exceeds the model's context length."}
	msgOverload         = messageText{"服务商当前负载过高。", "服務商目前的負載過高。", "The provider is overloaded."}
	msgCheckEffort      = messageText{"请检查推理力度和接口类型是否受所选模型支持", "請確認所選模型支援指定的推理力度與介面類型", "Check whether the model supports the reasoning effort and API type."}
	msgCheckAuth        = messageText{"请检查 API Key、认证方式和模型权限", "請檢查 API 金鑰、驗證方式和模型權限", "Check the API key, authentication method, and model permissions."}
	msgCheckModel       = messageText{"请检查完整的 API 地址和模型 ID", "請檢查完整的 API 網址與模型 ID", "Check the full API endpoint and model ID."}
	msgCheckQuota       = messageText{"请求受限，请检查服务商的额度或稍后重试", "請求受限，請檢查服務商的額度或稍後再試", "Check your provider quota or try again later."}
	msgCheckService     = messageText{"请检查 API 地址和服务状态", "請檢查 API 網址與服務狀態", "Check the API endpoint and service status."}

	msgStreamTooLarge   = messageText{"API 流式响应过大", "API 串流回應過大", "The API streaming response is too large"}
	msgStreamFormat     = messageText{"API 流式响应事件格式有误", "API 串流回應的事件格式有誤", "Invalid event in the API streaming response"}
	msgStreamIncomplete = messageText{"API 流式响应未生成完整文案", "API 串流回應未產生完整的提交訊息", "The API stream did not generate a complete commit message"}
	msgStreamTimeout    = messageText{"读取 API 流式响应超时", "讀取 API 串流回應逾時", "Timed out reading the API stream"}
	msgStreamRead       = messageText{"读取 API 流式响应失败", "無法讀取 API 串流回應", "Could not read the API stream"}
	msgStreamEOF        = messageText{"API 流式响应提前结束，未收到 response.completed", "API 串流回應提早結束，未收到 response.completed", "The API stream ended before response.completed"}
)
