# 0.1.2 - 2026-12-10

## 变更

- 升级到 AlonaBot SDK v0.6.0，安装本版本时请配套使用 Core v0.6.0（[#1](https://github.com/FlanChanXwO/alonabot-plugin-reread/pull/1)）。
- 插件入口、群消息注册与复读计数集中在 `plugin.go`，保留文字、图片与 OneBot 表情的阈值、概率复读和打断配置，方便直接修改简单插件（[#2](https://github.com/FlanChanXwO/alonabot-plugin-reread/pull/2)）。
- 发行提供五平台插件包，使用同一次解析的 SDK `@latest` 和匹配 CLI（[#3](https://github.com/FlanChanXwO/alonabot-plugin-reread/pull/3)）。
