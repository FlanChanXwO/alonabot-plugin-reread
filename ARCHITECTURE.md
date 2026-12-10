# 复读处理 / Reread handling

`cmd/alonabot-plugin-reread` 启动 SDK 进程。插件业务只在根目录的 `plugin.go`：`New` 为本实例注册一个消息兜底处理器。保留路由 ID `reread.message`，保留优先级 `-10` 与 Raw 阶段，使 Core 的命令和 Agent 阶段先获得消息。插件不对外注册聊天命令。

`identify` 为文字、图片和 OneBot 11 表情产生指纹。`reserve` 按适配器实例与完整会话维护各类型的最近计数，持锁期间决定是否回复并清空计数。图片读取和发信不持锁；窗口不保存图片字节。发送失败也不会撤回已取得的资格。重启插件清空状态，没有数据库或迁移。

The executable runs the SDK; the root package owns the fallback message handler and its per-instance, in-memory counters. It reserves the reply before sending so concurrent matching messages cannot send the same content twice in succession. Media I/O happens outside the lock. A send failure does not roll back the reservation.
