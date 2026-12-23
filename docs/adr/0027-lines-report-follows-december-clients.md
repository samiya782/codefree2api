# 行数上报跟随 2026-12 客户端抓包

2026-12-22 重新抓了 codefree-o 1.13.0、插件 3.4.1、CodeFree Space 1.6.0 的 `activity_record`。三种客户端都仍返回 `{"optResult":0}`，但自定义行数要真正落入研发云统计，请求形状必须和当前客户端一致。复核结果见 [docs/lines-recapture-2026-12-22.md](../lines-recapture-2026-12-22.md)。

- codefree-o 1.13.0 仍按工具名发 `tools_gen_*` 四条，`app`、`service`、`client.type` 都是 `codefree-o`。每条 POST 各自取时间，计划和采纳不再共用同一个时间戳。
- 插件 3.4.1 仍是一条 `agent_accepted_code_line` 加一条 `agent_accepted_code_count` 的请求；但它的 `projectId` 来自登录后查到的项目，`reqId` 来自工具采纳。自定义插件上报现在先按 `clientType=vscode` 查项目，并带 `reqId` 和查到的 `projectId`；查不到项目时 `projectId` 为 0。
- CodeFree Space 1.6.0 的 `activity_record` 正文改回 `application/json`。主窗口普通模式 `app` 是 `codefree-ide`，Spec 是 `codefree-ide-spec`，Agent 窗口是 `codefree-ide-agent-window`；`service` 和键名随智能体类型走：内置智能体是 `ide_agent` 加 `ide_agent_*`，数字员工是 `ide-digital-employee` 加 `agent_*`。`lines space spec` 现在发 1.6.0 的内置 Spec 形状，数字员工用 `--space-employee <名称>`，Agent 窗口用 `--space-agent-window`。
- 计划和采纳记录的时间戳相差 1 毫秒，按真实客户端的先计划后采纳顺序发送，避免同一时间戳落到同一次统计里。

ADR 0013、0016、0022、0026 的对应结论按本文更新。
