# Sourcetree AI 提交文案

`ai-commit` 从 Git 暂存区读取改动并生成提交文案，可在 Sourcetree 里调用，也可独立在终端使用。

## 安装与配置

在 GitHub 的 **Actions → Build and check** 中打开一次成功运行，从 **Artifacts** 下载对应系统和架构的压缩包。`arm64` 适用于 Apple 芯片和 Windows on ARM，`amd64` 适用于 64 位 Intel 或 AMD 处理器。

解压后，在可执行文件旁的 `config.json` 填入 API 地址、Key 和模型 ID。默认文案语言为简体中文，推理力度留空时使用模型默认值。从源码构建时，将 `config.example.json` 复制到可执行文件旁，命名为 `config.json`。

## 在 Sourcetree 中使用

在 Sourcetree 添加一条自定义操作。macOS 在 **Sourcetree → 设置 → 自定义操作**，Windows 在 **工具 → 选项 → 自定义操作**。菜单名填 **生成提交文案**，脚本选解压后的对应文件，参数留空。

| 系统 | 脚本文件 | 参数 |
| --- | --- | --- |
| macOS（Apple 芯片、Intel） | `ai-commit` | 留空 |
| Windows（Intel、AMD） | `ai-commit.exe` | 留空 |
| Windows（ARM64） | `ai-commit-arm64.exe` | 留空 |

在目标仓库窗口暂存改动后，选择 **操作 → 自定义操作 → 生成提交文案**。将剪贴板里的文案粘贴到提交框，检查后提交。首次使用可以勾选 **显示完整输出**，便于查看配置错误。出现仓库路径错误时，在参数栏试用 `--repo "$REPO"`。

## 在终端独立使用

准备好 Git 和生成文案所用的 AI API，在目标仓库运行 `git add` 暂存所需文件。将可执行文件所在目录加入 `PATH` 后，运行 `ai-commit --print`。Windows 可用 `ai-commit.exe --print` 或 `ai-commit-arm64.exe --print`。也可以直接运行可执行文件的完整路径。

加上 `--repo <仓库路径>` 可以从其他目录运行，加上 `--language en` 可以临时生成英文文案。省略 `--print` 时，文案会复制到剪贴板。

## 配置示例

```json
{
  "api_url": "https://your-api.example/v1/responses",
  "api_key": "填写你的 API Key",
  "model": "填写服务商给出的模型 ID",
  "reasoning_effort": "low",
  "language": "zh-CN"
}
```

`api_url` 填完整的请求地址。URL 以 `/responses`、`/chat/completions` 或 `/messages` 结尾时可自动识别。网关使用其他路径时，在配置里加上 `api_type`，值填 `responses`、`chat_completions` 或 `anthropic_messages`。

**Claude 原生接口**用 `https://api.anthropic.com/v1/messages` 或网关提供的 Messages 地址，`model` 填对应的 Claude 模型 ID。支持 effort 的模型可按服务商文档填写 `reasoning_effort`。模型支持自适应思考时，可加 `"claude_adaptive_thinking": true`。通过 OpenAI 兼容网关使用 Claude 时，地址和模型 ID 都按网关文档填写。

**语言**默认是 `zh-CN`。`language` 可填下表里的语言代码，也可填其他语言代码或语言名称，例如 `English` 或 `繁體中文`。想从菜单直接选语言，可以在 Sourcetree 添加另一条操作，命名为 **生成提交文案（英文）**，使用同一脚本，在参数栏填 `--language en`。

| 语言 | 常用代码 |
| --- | --- |
| 中文 | 简体 `zh-CN` / `zh-Hans`，繁体 `zh-TW` / `zh-HK` / `zh-Hant` |
| 英语 | `en`，美式 `en-US`，英式 `en-GB` |
| 日语、韩语 | `ja`、`ko` |
| 东南亚 | 越南语 `vi`、泰语 `th`、印尼语 `id`、马来语 `ms`、菲律宾语 `fil` |
| 南亚 | 印地语 `hi`、孟加拉语 `bn`、泰米尔语 `ta`、乌尔都语 `ur` |
| 中东 | 阿拉伯语 `ar`、波斯语 `fa`、希伯来语 `he`、土耳其语 `tr` |
| 法语、西班牙语、葡萄牙语 | `fr` / `fr-CA`，`es` / `es-ES` / `es-MX`，`pt` / `pt-BR` / `pt-PT` |
| 西欧、北欧 | 德语 `de`、意大利语 `it`、荷兰语 `nl`、瑞典语 `sv`、丹麦语 `da`、挪威博克马尔语 `nb`、芬兰语 `fi` |
| 中欧、东欧和南欧 | 波兰语 `pl`、捷克语 `cs`、匈牙利语 `hu`、罗马尼亚语 `ro`、希腊语 `el`、乌克兰语 `uk`、俄语 `ru` |
| 东非 | 斯瓦希里语 `sw` |

**推理力度**按模型支持的值填写。工具会按接口发送对应字段：Responses 的 `reasoning.effort`、Chat Completions 的 `reasoning_effort`、Messages 的 `output_config.effort`。

工具会把暂存差异发送到配置的 API。改动较大时使用变更统计和部分补丁。配置文件里存有 Key 时请留在本机。

## 可选设置

| 字段 | 用途 |
| --- | --- |
| `api_key_env` | 从 Sourcetree 进程可见的环境变量读取 API Key。可与空白的 `api_key` 一起使用。 |
| `auth_type` | 自定义认证方式。Messages 默认发 `x-api-key`，另外两种接口默认发 `Authorization: Bearer`。网关有不同要求时可填 `bearer` 或 `x-api-key`。 |
| `git_path` | 自定义 Git 可执行文件的绝对路径。通常可以自动找到系统 Git 或 Sourcetree 内置 Git。 |
| `prompt_file` | 自定义提示词文件的路径，使用 UTF-8。相对路径以 `config.json` 所在目录为基准。 |

## 使用自己的提示词

在配置里填写 `"prompt_file": "team-prompt.txt"`，然后把该文件放到配置旁边。文件在其他目录时，也可以填写绝对路径。

文件可读取且包含非空 UTF-8 文本时，系统提示词采用该文件的内容。配置留空、文件无法读取或内容为空时，自动使用二进制里内嵌的默认提示词。语言通过用户输入首行的 `Commit message language:` 传递，暂存差异放在 `Staged Git diff:` 标题下。自定义提示词可以按需使用这些信息。

## 构建与代码检查

GitHub Actions 在 macOS 和 Windows 上分别构建 ARM64 与 x64 版本。每个环境都会运行 Go 测试、代码检查和可执行文件的 `--help` 检查，并上传对应压缩包。

提示词来自 `src/prompt.txt`，Go 在构建时直接将它嵌入可执行文件。修改提示词后重新构建即可。

本地使用 Go 1.26 和 golangci-lint v2.15.0，在 `src` 目录运行以下命令。

```sh
golangci-lint fmt
golangci-lint run
go test ./...
go build -o ai-commit .
```

Windows 构建时将输出文件名改为 `ai-commit.exe`。`fmt` 使用 goimports 写回格式，CI 用同一配置检查代码和导入格式。
