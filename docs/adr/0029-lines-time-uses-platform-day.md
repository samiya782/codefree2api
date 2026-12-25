# 行数上报时间使用平台时区

研发云后台按 `activity_record` 的 `time` 字段日期归入每日快照。真实 Space/插件在 Windows 上用本地时间（UTC+8）上报；WSL 的 `codefree2api lines` 若使用 WSL 时区（例如 PST），记录会落到前一天，后台当天统计看不到。

`codefree2api lines` 的三种方式（codefree-o、plugin、space）现在统一按 `Asia/Shanghai` 格式化 `time`，与研发云的统计日期保持一致；codefree-o 的 `subKey` 和三类请求的其余字段不变。实测同日真实 Space 的 4 次代码操作上报 4+1+3+3=11 行，而后台当天只显示这 11 行；把 WSL 的 `time` 从 12-23 改为 12-24 后，命令上报才能进入当天快照。
