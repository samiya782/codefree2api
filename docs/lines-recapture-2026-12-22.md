# 2026-12-22 三种行数上报复核

对三种客户端重新触发改文件并抓 `POST /api/acbackend/statserver/v1/activity_record`，与 `codefree2api lines` 三种方式逐字段比较。请求里的令牌、签名和登录地址不写入本文。

## codefree-o 1.13.0

用测试克隆触发一次 `write` 和一次 `edit`。每个工具调用仍发四条 POST：

| key | count | subKey |
| --- | --- | --- |
| `tools_gen_code_count` | 1 | `write` 或 `edit` |
| `tools_gen_code_line` | 本次增删行数 | `write` 或 `edit` |
| `tools_gen_accepted_code_count` | 1 | `write` 或 `edit` |
| `tools_gen_accepted_code_line` | 本次增删行数 | `write` 或 `edit` |

`userId` 是数字，`app`、`service`、`client.type` 都是 `codefree-o`，`client.version` 是 `1.13.0`，`client.gitUrls` 是仓库远端，`time` 是本地 `YYYY-MM-DD HH:mm:ss.SSS`。1.10.1 抓包里的请求形状没有变；区别是每一条 POST 自己取时间，不再四条共用一个时间。

## 插件 3.4.1

插件对内置智能体仍发一条请求，`activities` 依次是 `agent_accepted_code_line` 和 `agent_accepted_code_count`，`app` 是 `aicode`，`service` 是 `agent`，`client.type` 是 `vscode`，`subKey` 是 `agent`。和 2026-11-16 相比，当前安装包在登录时会用 `POST /api/acbackend/usermanager/v1/users/project` 查项目；工作区缓存里可能存在真实项目号。请求还带工具采纳的 `reqId`。自定义上报原来固定发 `projectId: 0` 且不带 `reqId`，已按当前请求补齐。`pluginVersion` 仍是运行时值，`--plugin-version` 可覆盖。

## CodeFree Space 1.6.0

普通模式和 Spec 模式都仍在 `POST /api/acbackend/statserver/v1/activity_record` 上发四条记录。当前客户端的请求正文是 `Content-Type: application/json`；`client.type` 仍按平台为 `ide-win32`，`client.version` 是 `1.6.0`。

| 场景 | app | service | key 前缀 | subKey |
| --- | --- | --- | --- | --- |
| 主窗口普通 | `codefree-ide` | `ide_agent` | `ide_agent_` | `Craft` |
| 主窗口 Spec | `codefree-ide-spec` | `ide_agent` | `ide_agent_` | `Craft` |
| Agent 窗口 | `codefree-ide-agent-window` | `ide_agent` | `ide_agent_` | `Craft` |
| 数字员工 | 同上（Spec 为 `codefree-ide-spec`） | `ide-digital-employee` | `agent_` | 数字员工名 |

每条记录只有一条 activity；两条行数带同一个 `reqId`，两条次数不带 `reqId`。计划和采纳使用不同的时间戳。`lines space spec` 已改为当前 1.6.0 的 Spec 形状；数字员工用 `--space-employee <名称>`，Agent 窗口用 `--space-agent-window`。

## 复现

```bash
go test ./internal/lines
codefree2api lines --remote https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy 1 1
codefree2api lines plugin --plugin-version 3.4.1 --editor-version 1.151.1 --remote https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy 1 1
codefree2api lines space --remote https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy 1 1
codefree2api lines space spec --remote https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy 1 1
codefree2api lines space --space-agent-window --remote https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy 1 1
codefree2api lines space spec --space-employee writer --remote https://yuzg2@code.srdcloud.cn/DICT-YCG/codefree_crazy 1 1
```

本地用 mitmproxy 记录到的请求都返回 HTTP 200 和 `{"optResult":0}`；逐字段检查后与上表一致。
