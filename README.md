# CommitDraft

[简体中文](README.zh-CN.md)

CommitDraft drafts a Git commit message from your staged changes. Run it as a Sourcetree custom action to copy the draft to your clipboard, or use it from a terminal.

## 1. Download and configure

1. Open [GitHub Actions → Build and check](https://github.com/RongStudy/commit-draft/actions/workflows/build.yml). Open a successful run and download the archive for your system from **Artifacts**. GitHub may ask you to sign in.
2. Extract the archive to a folder you'll keep. Keep the executable and `config.json` in that same folder.

   | System | Archive | Executable |
   | --- | --- | --- |
   | macOS with Apple silicon | `commit-deaft-macos-arm64.tar.gz` | `ai-commit` |
   | macOS with an Intel processor | `commit-deaft-macos-amd64.tar.gz` | `ai-commit` |
   | Windows on ARM | `commit-deaft-windows-arm64.zip` | `ai-commit-arm64.exe` |
   | Windows with a 64-bit Intel or AMD processor | `commit-deaft-windows-amd64.zip` | `ai-commit.exe` |

3. Open `config.json` in a text editor and enter your provider's full API endpoint, API key, and model ID. This example uses an OpenAI-compatible Responses endpoint. Change the URL and `api_type` together if your provider uses a different API. [API settings](#api-settings)

   ```json
   {
     "api_url": "https://your-api.example/v1/responses",
     "api_type": "responses",
     "api_key": "YOUR_API_KEY",
     "model": "YOUR_MODEL_ID",
     "reasoning_effort": "",
     "language": "en",
     "stream": false
   }
   ```

When building from source, copy `config.example.json` beside the executable as `config.json`.

## 2. Add the Sourcetree custom action

1. Open the **Custom Actions** tab. On macOS, go to **Sourcetree → Settings** (**Preferences** in some versions). On Windows, go to **Tools → Options**.
2. Click **Add** and fill in the form.

   | Field | What to enter |
   | --- | --- |
   | **Menu Caption** | `Generate commit message` |
   | **Script to run** | Browse to the executable you extracted and select the file itself. |
   | **Parameters** | Leave blank. |
   | **Open in Separate Window** | Leave unchecked. |
   | **Show Full Output** | Check this for the first run so you can see messages and errors. |

3. Click **OK** to save. Close the settings window if it stays open.

## 3. Generate a message in Sourcetree

1. Open your repository, go to **File Status**, and move the changes you want to commit into **Staged files**.
2. Choose **Actions → Custom Actions → Generate commit message**. Sourcetree runs the tool in the current repository.
3. When CommitDraft confirms it copied the message to the clipboard, paste into the commit field with **⌘V** on macOS or **Ctrl+V** on Windows. Review the draft and click **Commit** when ready.

### Troubleshooting

| What you see | What to check |
| --- | --- |
| `flag provided but not defined` with `--repo` in the output | Clear **Parameters**. If you enter `--repo "$REPO"`, Sourcetree may pass the flag and the expanded path as a single argument. |
| A message saying there are no staged changes | Move the intended changes into **Staged files** in the repository window. |
| A configuration or model error | Check that `config.json` is next to the selected executable, is valid JSON, and contains the actual model ID. |
| An HTML response or a response-format error | Check the full API endpoint and `api_type`. If your Responses gateway requires SSE, set `"stream": true`. |

## Use from a terminal

Run `git add` to stage the changes. From the repository, run `ai-commit --print` if the executable is on your `PATH`, or run it by its full path. On Windows, use `ai-commit.exe --print` or `ai-commit-arm64.exe --print`.

Use `--repo "/path/to/repo"` to run from a different directory, `--language en` to override the configured language for this run, or `--config "/path/to/config.json"` to choose a different configuration file. Omit `--print` to copy the draft to the clipboard.

## API settings

Set `api_url` to the full request endpoint. CommitDraft infers the API from the URL suffix when `api_type` is omitted. For gateways with custom paths, set `api_type` explicitly.

| API | `api_type` | Typical endpoint suffix | Effort field sent |
| --- | --- | --- | --- |
| OpenAI Responses | `responses` | `/v1/responses` | `reasoning.effort` |
| OpenAI Chat Completions | `chat_completions` | `/v1/chat/completions` | `reasoning_effort` |
| Anthropic Messages | `anthropic_messages` | `/v1/messages` | `output_config.effort` |

For native Claude, use `https://api.anthropic.com/v1/messages` or your gateway's Messages endpoint and set the corresponding Claude model ID. Claude models exposed through an OpenAI-compatible gateway use the gateway's endpoint and model ID.

| Setting | Behavior |
| --- | --- |
| `language` | Language for the draft and tool messages. Defaults to `zh-CN`. Accepts a language code or name, such as `en`, `zh-TW`, `ja`, or `English`. [Common language codes](README.zh-CN.md#常用语言代码) |
| `reasoning_effort` | Leave blank to use the model's default. Use a value your model supports. |
| `stream` | Set to `true` for Responses gateways that require SSE. Defaults to `false`. The draft is copied or printed when the stream completes. |
| `claude_adaptive_thinking` | Set to `true` if your Anthropic Messages model supports adaptive thinking. |
| `api_key_env` | Name of an environment variable visible to the process. If set and populated, it supplies the API key. |
| `auth_type` | Defaults to `x-api-key` for Anthropic Messages and `bearer` for OpenAI-compatible APIs. Set it explicitly if your gateway uses different authentication. |
| `git_path` | Absolute path to the Git executable. CommitDraft normally finds system Git or Sourcetree's bundled Git. |
| `prompt_file` | Path to a custom UTF-8 prompt. Relative paths are resolved from the directory containing `config.json`. |

Help, warnings, and errors are available in Simplified Chinese, Traditional Chinese, and English. For other draft languages, CommitDraft displays tool messages in English. If the configuration cannot be read, the tool uses `--language` when provided and Simplified Chinese otherwise.

CommitDraft sends the staged diff to the configured API. For large changes, it sends the change summary and part of the patch. Keep API keys out of version control.

Use HTTPS for remote APIs. HTTP remains available for local proxies and trusted private networks. CommitDraft warns on stderr before an HTTP request because the API key and staged diff travel without encryption.

For an unsuccessful HTTP response, CommitDraft shows the status and a short explanation when it recognizes the provider's error code or type. Unknown errors receive a status-based hint. The raw response body stays out of the output.

## Use your own prompt

Set `"prompt_file": "team-prompt.txt"` and put the file beside `config.json`. An absolute path also works. CommitDraft uses the file's contents as the complete system prompt when it can read non-empty UTF-8 text. If the configured file is missing, unreadable, empty, or invalid UTF-8, it warns on stderr and falls back to its embedded Conventional Commits prompt. Leave the setting blank to use the embedded prompt by default.

The model receives the requested language on the `Commit message language:` line and the staged patch under the `Staged Git diff:` heading. A custom prompt can refer to those fields.

## Build and check

GitHub Actions runs the tests, lint checks, and an executable smoke test on macOS and Windows for both ARM64 and x64. Each job uploads its archive.

Go embeds `src/prompt.txt` in the executable. Rebuild after editing the default prompt. From the `src` directory, use Go 1.26 and golangci-lint v2.15.0.

```sh
golangci-lint fmt
golangci-lint run
go test ./...
go build -o ai-commit .
```

On Windows, use `go build -o ai-commit.exe .`. The formatter uses goimports, and CI checks imports with the same configuration.
