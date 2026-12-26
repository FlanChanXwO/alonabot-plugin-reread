[English](README.md) · 简体中文

# AlonaBot 复读姬

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-reread/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-reread/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-reread/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-reread.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

群友重复发送同一条消息时，机器人可以跟着复读，也可能回复 **打断！**。不用输入命令。

## 安装

从源码构建的插件仅支持**组件协议 3.0**。请用 `go.mod` 锁定的 SDK 构建 CLI，并成套升级 Core 和全部组件，不能混用协议 2 的包。

使用 Go 1.27.5 和 配套的 AlonaBot CLI，按 Core 主机的平台打包（以 Linux x86-64 为例）：

```sh
alonabot pack . --target linux/amd64 --out dist
```

在 Core 主机的 WebUI 导入生成的归档，或运行 `alonabot plugin install <归档路径> --data-dir <Core 数据目录>`。

## 使用

默认情况下，两位群友轮流发送同一句话，第 4 条就有机会触发。图片按文件内容比对，阈值是 3 条；OneBot 11 表情按表情 ID 比对，阈值是 2 条。只统计群内单段消息。

达到阈值后，每次匹配有 80% 的概率回复；触发回复后，有 10% 的概率打断而非复读。想试一下，可在 WebUI 设置 `text_threshold=2`、`reread_prob=1`、`interrupt_prob=0`，再让两位群友各发一次相同文字。

[使用指南](docs/agent/usage.md) · [配置与默认值](plugin_config_schema.json) · [计数规则](ARCHITECTURE.md) · [开发指南](docs/agent/development.md) · [参与贡献](CONTRIBUTING.zh-CN.md) · [MIT 许可](LICENSE)

功能参考 [Zhalslar/astrbot_plugin_reread](https://github.com/Zhalslar/astrbot_plugin_reread) v2.0.0。
