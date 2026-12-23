# CodeFree Space 的版本缺省是 1.6.0

`client.version` 缺省写 `1.6.0`，这是 2026-12-22 复核过请求形状的 `artifactVersion`。`--space-version` 改成指定版本。要查最新时，登录后走 `GET /api/acbackend/ideservice/v1/ide-releases`。`ide_release` 对象目录没有签名时列不出来。
