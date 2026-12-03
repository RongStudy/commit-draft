# CommitDraft

[English](README.md)

CommitDraft 根据 Git 暂存区的改动起草提交文案。你可以通过 Sourcetree 自定义操作将文案复制到剪贴板，也可以在终端直接使用。

## 1. 下载与配置

1. 打开 [GitHub Actions → Build and check](https://github.com/RongStudy/commit-draft/actions/workflows/build.yml)，进入一次成功运行的详情页，从 **Artifacts** 下载与系统和芯片对应的压缩包。GitHub 可能会要求登录。
2. 解压到一个固定目录，把可执行文件和 `config.json` 放在同一目录。

   | 系统 | 压缩包 | 可执行文件 |
   | --- | --- | --- |
   | macOS（Apple 芯片） | `commit-deaft-macos-arm64.tar.gz` | `ai-commit` |
   | macOS（Intel 芯片） | `commit-deaft-macos-amd64.tar.gz` | `ai-commit` |
   | Windows（ARM64） | `commit-deaft-windows-arm64.zip` | `ai-commit-arm64.exe` |
   | Windows（64 位 Intel 或 AMD） | `commit-deaft-windows-amd64.zip` | `ai-commit.exe` |

3. 用文本编辑器打开 `config.json`，填写服务商提供的完整 API 地址、API Key 和模型 ID。下面以 OpenAI 兼容的 Responses 接口为例。使用其他接口时，对照配置表一起调整地址和 `api_type`。[API 配置](#api-配置)

   ```json
   {
     "api_url": "https://your-api.example/v1/responses",
     "api_type": "responses",
     "api_key": "YOUR_API_KEY",
     "model": "YOUR_MODEL_ID",
     "reasoning_effort": "",
     "language": "zh-CN",
     "stream": false
   }
   ```

从源码构建时，把 `config.example.json` 复制到可执行文件旁，命名为 `config.json`。

## 2. 添加 Sourcetree 自定义操作

1. 打开 **自定义操作（Custom Actions）** 标签页。macOS 从 **Sourcetree → 设置（Settings）** 进入，部分版本显示为 **偏好设置（Preferences）**。Windows 从 **工具（Tools）→ 选项（Options）** 进入。
2. 点击 **添加（Add）**，填写下表。

   | 字段 | 填写方式 |
   | --- | --- |
   | **菜单名称（Menu Caption）** | `生成提交文案` |
   | **要运行的脚本（Script to run）** | 浏览并选中解压得到的可执行文件。 |
   | **参数（Parameters）** | 留空。 |
   | **在单独窗口中打开（Open in Separate Window）** | 保持未勾选。 |
   | **显示完整输出（Show Full Output）** | 首次使用时勾选，方便查看运行结果和错误。 |

3. 点击 **OK** 保存。如果设置窗口仍然打开，可以将其关闭。

## 3. 在 Sourcetree 生成提交文案

1. 打开目标仓库，进入 **文件状态（File Status）**，把本次要提交的改动加入 **已暂存文件（Staged files）**。
2. 选择 **操作（Actions）→ 自定义操作（Custom Actions）→ 生成提交文案**。Sourcetree 会在当前仓库目录运行工具。
3. 看到文案已复制到剪贴板的提示后，到提交框粘贴。macOS 按 **⌘V**，Windows 按 **Ctrl+V**。检查或编辑文案后，点击 **提交（Commit）**。

### 常见问题

| 现象 | 处理方法 |
| --- | --- |
| 出现 `flag provided but not defined`，输出里带有 `--repo` | 清空 **参数（Parameters）**。填入 `--repo "$REPO"` 时，Sourcetree 有时会把选项和展开后的路径合成一个参数。 |
| 提示没有已暂存的改动 | 回到仓库窗口，把本次要提交的改动加入 **已暂存文件（Staged files）**。 |
| 提示配置或模型有误 | 检查 `config.json` 是否在可执行文件旁，JSON 是否有效，以及是否填入了服务商的模型 ID。 |
| 提示 API 返回 HTML 或响应格式有误 | 检查 API 地址是否为完整请求接口，并确认 `api_type`。网关的 Responses 需要 SSE 时，设为 `"stream": true`。 |

## 在终端独立使用

运行 `git add` 暂存所需改动。把可执行文件所在目录放到 `PATH` 后，可在仓库目录运行 `ai-commit --print`。也可以直接运行可执行文件的完整路径。Windows 使用 `ai-commit.exe --print` 或 `ai-commit-arm64.exe --print`。

在仓库以外运行时，加上 `--repo "/path/to/repo"`。传入 `--language en` 可以临时生成英文文案，`--config "/path/to/config.json"` 可以指定另一份配置。省略 `--print` 时，文案会复制到剪贴板。

## API 配置

`api_url` 填完整的请求地址。省略 `api_type` 时，工具根据 URL 末尾自动识别接口。网关使用自定义路径时，请显式填写 `api_type`。

| 接口 | `api_type` | 常见地址后缀 | 请求使用的推理力度字段 |
| --- | --- | --- | --- |
| OpenAI Responses | `responses` | `/v1/responses` | `reasoning.effort` |
| OpenAI Chat Completions | `chat_completions` | `/v1/chat/completions` | `reasoning_effort` |
| Anthropic Messages | `anthropic_messages` | `/v1/messages` | `output_config.effort` |

使用 Claude 原生接口时，可填 `https://api.anthropic.com/v1/messages` 或网关提供的 Messages 地址，并填写对应的 Claude 模型 ID。通过 OpenAI 兼容网关使用 Claude 时，按网关文档填写对应的接口地址和模型 ID。

| 配置项 | 用途 |
| --- | --- |
| `language` | 提交文案和工具提示的语言，默认是 `zh-CN`。支持语言代码和语言名称，如 `en`、`zh-TW`、`ja` 或 `English`。 |
| `reasoning_effort` | 留空使用模型默认值。自定义时填写模型支持的值。 |
| `stream` | Responses 网关要求 SSE 时设为 `true`，默认 `false`。工具等流式响应完成后，再复制或打印文案。 |
| `claude_adaptive_thinking` | 所用 Anthropic Messages 模型支持自适应思考时，可设为 `true`。 |
| `api_key_env` | 进程可见的环境变量名。变量有值时，用它提供 API Key。 |
| `auth_type` | Anthropic Messages 默认使用 `x-api-key`，OpenAI 兼容接口默认使用 `bearer`。网关的认证方式不同时可手动指定。 |
| `git_path` | Git 可执行文件的绝对路径。通常能自动找到系统 Git 或 Sourcetree 内置 Git。 |
| `prompt_file` | 自定义 UTF-8 提示词文件的路径。相对路径以 `config.json` 所在目录为准。 |

帮助、警告和错误提示支持简体中文、繁体中文和英文。选择其他语言时，提交文案仍按所选语言生成，工具提示使用英文。读取不到配置时，工具提示优先使用 `--language` 指定的语言，默认使用简体中文。

工具会把暂存差异发到配置的 API。改动较大时会发送变更统计和部分补丁。请把含有 API Key 的配置留在本机。

远端 API 建议使用 HTTPS。HTTP 仍可用于本机代理和可信内网。发起 HTTP 请求前，工具会在 stderr 提醒 API Key 和暂存差异将以明文传输。

API 返回失败状态时，工具会展示 HTTP 状态码，并根据识别到的服务商错误码或类型给出简短说明。无法识别时会给出对应状态码的排查提示。原始响应正文不会输出。

### 常用语言代码

| 语言 | 常用代码 |
| --- | --- |
| 中文 | 简体 `zh-CN`、`zh-Hans`，繁体 `zh-TW`、`zh-HK`、`zh-Hant` |
| 英语 | `en`，美式 `en-US`，英式 `en-GB` |
| 日语、韩语 | `ja`、`ko` |
| 东南亚 | 越南语 `vi`、泰语 `th`、印尼语 `id`、马来语 `ms`、菲律宾语 `fil` |
| 南亚 | 印地语 `hi`、孟加拉语 `bn`、泰米尔语 `ta`、乌尔都语 `ur` |
| 中东 | 阿拉伯语 `ar`、波斯语 `fa`、希伯来语 `he`、土耳其语 `tr` |
| 法语、西班牙语、葡萄牙语 | `fr`、`fr-CA`，`es`、`es-ES`、`es-MX`，`pt`、`pt-BR`、`pt-PT` |
| 西欧、北欧 | 德语 `de`、意大利语 `it`、荷兰语 `nl`、瑞典语 `sv`、丹麦语 `da`、挪威博克马尔语 `nb`、芬兰语 `fi` |
| 中欧、东欧和南欧 | 波兰语 `pl`、捷克语 `cs`、匈牙利语 `hu`、罗马尼亚语 `ro`、希腊语 `el`、乌克兰语 `uk`、俄语 `ru` |
| 东非 | 斯瓦希里语 `sw` |

## 使用自己的提示词

在配置里填写 `"prompt_file": "team-prompt.txt"`，然后把该文件放到配置旁，也可以填写绝对路径。文件可读且包含非空 UTF-8 文本时，工具完整采用该文件作为系统提示词。如果指定的文件不存在、无法读取、为空或 UTF-8 编码无效，工具会在 stderr 提示原因，并回退到二进制内嵌的 Conventional Commits 提示词。配置留空时直接使用内嵌提示词。

输出语言通过 `Commit message language:` 首行传递，暂存差异在 `Staged Git diff:` 标题下。自定义提示词可以引用这两项信息。

## 构建与代码检查

GitHub Actions 分别在 macOS 和 Windows 的 ARM64、x64 环境中运行 Go 测试、代码检查和可执行文件的 `--help` 检查，并上传压缩包。

Go 在构建时把 `src/prompt.txt` 内嵌到可执行文件。修改默认提示词后需要重新构建。使用 Go 1.26 和 golangci-lint v2.15.0，在 `src` 目录运行以下命令。

```sh
golangci-lint fmt
golangci-lint run
go test ./...
go build -o ai-commit .
```

Windows 上使用 `go build -o ai-commit.exe .`。格式化由 goimports 完成，CI 使用同一配置检查导入格式。
