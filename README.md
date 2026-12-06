# 复读姬

[简体中文](README.zh-CN.md)

Repeat consecutive group text, images or OneBot faces using configurable thresholds and probabilities, with account and conversation isolation.

Send the same single-segment text, image or OneBot face consecutively in a group. `text_threshold`, `image_threshold` and `face_threshold` control counts; `reread_prob` and `interrupt_prob` are between 0 and 1. `need_different` requires alternating users. Messages mentioning the bot, consumed commands and multi-segment messages are skipped. Windows and deduplication reset on process restart. Images are read and uploaded using managed media. MIT license; behavior references Zhalslar/astrbot_plugin_reread v2.0.0.

## Development

Generated from FlanChanXwO/alonabot-plugin-template and organized like the RSS plugin. SDK updates use `@latest` in CI and release builds; build the CLI from the resolved SDK.

[Usage](docs/usage.md) · [Development](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Standards](docs/coding-standards.md) · [Contributing](CONTRIBUTING.md)
