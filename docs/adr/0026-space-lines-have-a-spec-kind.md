# CodeFree Space 行数分普通和 spec

CodeFree Space 的 spec 行数使用 `app` `codefree-ide-spec`。2026-12-22 对 1.6.0 的复核里，内置 Spec 模式仍是 `service` `ide_agent`、四条 `ide_agent_*` 键、`subKey` `Craft`；数字员工使用 `service` `ide-digital-employee`、四条 `agent_*` 键，`subKey` 是数字员工名。两条行数共用一个 `reqId`，两条次数不带 `reqId`。`client.type` 同样是 `ide-win32`，正文是 `application/json`。`lines space` 发普通主窗口，`lines space spec` 发内置 Spec，`--space-employee <名称>` 切换为数字员工，`--space-agent-window` 把 `app` 写成 `codefree-ide-agent-window`。一次命令只发一种。项目查询仍用 `clientType` `codefree-ide`。
