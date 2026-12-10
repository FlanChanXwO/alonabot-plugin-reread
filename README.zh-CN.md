[English](README.md) · 简体中文

# AlonaBot 复读姬

群友重复发送相同的文字、图片或 OneBot 11 表情时，机器人可以跟着复读，也可以回复 **打断！**。插件没有聊天命令。

## 安装

使用 Go 1.27.3 和与 [SDK](go.mod) 匹配的 AlonaBot v0.6.0 CLI，在本仓库目录打包。以 Linux x86-64 服务器为例：

```sh
alonabot pack . --target linux/amd64 --out dist
```

在 Core 主机的 WebUI 导入生成的归档，或运行 `alonabot install --archive <归档路径> --data-dir <Core 数据目录>`。其他操作系统或架构请替换打包目标。

## 使用

按默认配置，小明、小红、小明、小红依次发出同一句纯文本，第 4 条便有机会触发复读。图片按实际字节而非文件 ID 比对；OneBot 11 表情按表情 ID 比对。

只统计群内单段消息。私聊、发给机器人的定向消息、机器人自己的消息，以及在此兜底处理器之前已被拦下的命令均不计数。各适配器实例、会话和消息类型独立计数。触发后清空本会话的三类计数；刚触发的内容不会再次触发，直到其他内容触发。状态仅在内存中，重启即清空。

## 配置

所有字段均支持会话 Profile，可在 WebUI 设置。完整类型和默认值见[配置声明](plugin_config_schema.json)。

| 字段 | 默认值 | 作用 |
| --- | --- | --- |
| `enabled` | `true` | 是否计数和回复。 |
| `need_different` | `true` | 对同类匹配消息要求相邻发送者不同；同一人连续发送会从 1 重新计数。 |
| `text_threshold` | `4` | 相同文字的触发阈值。 |
| `image_threshold` | `3` | 相同图片的触发阈值。 |
| `face_threshold` | `2` | 相同 OneBot 11 表情的触发阈值。 |
| `reread_prob` | `0.8` | 达到阈值后，每次符合条件的匹配触发回复的概率。 |
| `interrupt_prob` | `0.1` | 触发后用固定中文 **打断！** 替代原内容的概率。 |

阈值须为正数，概率范围为 0～1。想直接验证效果，可设 `text_threshold=2`、`reread_prob=1`、`interrupt_prob=0`，让两位群友各发一次相同文字。

[开发指南](docs/development.zh-CN.md) · [架构](ARCHITECTURE.md) · [参与贡献](CONTRIBUTING.zh-CN.md) · [MIT 许可](LICENSE)。功能参考 [Zhalslar/astrbot_plugin_reread](https://github.com/Zhalslar/astrbot_plugin_reread) v2.0.0。
