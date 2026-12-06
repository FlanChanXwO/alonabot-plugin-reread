# 复读姬

同群不同用户连续发送相同的单段文字、图片或 QQ 表情，达到阈值后机器人按概率复读，也可以按概率回复“打断！”。

`text_threshold`、`image_threshold`、`face_threshold` 分别控制阈值；`reread_prob` 与 `interrupt_prob` 取 0～1。`need_different` 要求相邻参与者不同。窗口按账号、群聊和消息类型隔离。群聊 @ 机器人、已消费命令、多片段消息跳过。

复读后清空窗口，最近已复读内容会持续去重，直到复读另一内容。图片读取入站字节生成内容指纹，窗口只保存指纹；发送时经 SDK 媒体上传，保留原图。状态只驻留当前插件进程，重启重新计数。

功能参考服务器现有的 `astrbot_plugin_reread` v2.0.0（元数据：Zhalslar/astrbot_plugin_reread），保留上游 MIT 许可。

基于 AlonaBot Go SDK v0.5.0，使用同版本 CLI 构建：

```fish
alonabot check .
alonabot test .
alonabot pack . --target linux/amd64
```

管理页面中的插件配置支持中英文。会话差异在 AlonaBot 的分组配置中设置，字段均声明了 `profile: true`。群聊范围、黑白名单和用户禁用使用 Core 的现有管理功能。

## 工程与开发

按账号、群和消息类型统计连续文字、图片和 QQ 表情，达到阈值后按概率复读或打断。

基于个人模板创建，工程维护方式沿用 RSS 插件。SDK 与 CI／发行使用 `@latest`，CLI 与实际解析的 SDK 匹配。

[使用](docs/usage.zh-CN.md) · [开发](docs/development.zh-CN.md) · [架构](ARCHITECTURE.md) · [规范](docs/coding-standards.zh-CN.md) · [贡献](CONTRIBUTING.zh-CN.md)
