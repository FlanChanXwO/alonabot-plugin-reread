English · [简体中文](README.zh-CN.md)

# Reread for AlonaBot

<a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-reread/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-reread.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>

When group members repeat the same message, the bot can echo it or reply **打断！** instead. No chat command is needed.

## Install

Use Go 1.27.3 and the AlonaBot v0.6.0 CLI to package for your Core host (Linux x86-64 shown):

```sh
alonabot pack . --target linux/amd64 --out dist
```

Import the archive in WebUI, or run `alonabot install --archive <archive> --data-dir <core-data-directory>` on the Core host.

## Use

With the defaults, two group members taking turns sending the same text can trigger a reply on the fourth message. Images match by their bytes (3 matching messages); OneBot 11 faces match by face ID (2 matching messages). Only single-segment group messages count.

Each eligible match has an 80% chance to trigger. Of those replies, 10% interrupt instead of echoing. For a quick test, set `text_threshold=2`, `reread_prob=1` and `interrupt_prob=0` in WebUI, then have two people send the same text once each.

[Usage guide](docs/usage.md) · [Configuration and defaults](plugin_config_schema.json) · [Counter behavior](ARCHITECTURE.md) · [Development](docs/development.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)

Inspired by [Zhalslar/astrbot_plugin_reread](https://github.com/Zhalslar/astrbot_plugin_reread) v2.0.0.
