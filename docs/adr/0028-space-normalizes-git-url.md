# CodeFree Space 行数使用规范化的远端

CodeFree Space 的认证扩展读取 git remote 时，会去掉 HTTP(S) 地址里的用户名、密码、查询和片段，SSH 地址保留用户名。`codefree2api lines space` 和 `lines space spec` 现在按同样规则规范化全部远端；项目查询、请求头 `gitUrls` 以及正文的 `client.gitUrl` 和 `client.gitUrls` 都使用规范化后的地址，确保云端能把上报关联到研发云项目。

VS Code 插件只去掉 HTTP(S) 地址里的端口并 trim，保留用户名；`lines plugin` 按插件规则只规范化 `gitUrls`，`client.gitUrl` 仍取 `.git/config` 里的原始地址。codefree-o 保留原始 `git remote get-url` 结果。

插件版本默认先读取本机已安装的 `srdcloud.srd-copilot-vscode-*` 扩展（WSL 下也会查看 Windows 用户目录），取最高版本；本机找不到时才回退到组件接口。
