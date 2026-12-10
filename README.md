English · [简体中文](README.zh-CN.md)

# Reread for AlonaBot

When group members repeat the same text, image or OneBot 11 face, the bot can join in or reply with **打断！** instead. There are no chat commands.

## Install

Build this checkout with Go 1.27.3 and the AlonaBot CLI matching the [pinned SDK](go.mod) (v0.6.0). For a Linux x86-64 host:

```sh
alonabot pack . --target linux/amd64 --out dist
```

On the Core host, import the resulting archive in WebUI, or pass its path to `alonabot install --archive <archive> --data-dir <core-data-directory>`. Choose a different target when packaging for another OS or architecture.

## Use

With the defaults, Alice, Bob, Alice and Bob sending the same single text segment gives the bot a chance to reply on the fourth message. A repeated image is compared by its bytes, not its incoming file ID. Faces are compared by their OneBot 11 face ID.

Only single-segment group messages count. Direct messages, messages addressed to the bot, its own messages and commands intercepted before the raw-message handler do not count. Each adapter instance and conversation has a separate window for each message type. Triggering a reply clears all three windows in that conversation; the most recently triggered content cannot trigger again until something else does. Restarting the plugin clears this in-memory state.

## Configuration

All fields support conversation Profiles. Set these values in WebUI; see the [schema](plugin_config_schema.json) for types and defaults.

| Field | Default | Effect |
| --- | --- | --- |
| `enabled` | `true` | Enable counting and replies. |
| `need_different` | `true` | Consecutive matches of the same type must come from different senders. Repeating alone restarts that count at one. |
| `text_threshold` | `4` | Matching text messages required. |
| `image_threshold` | `3` | Matching images required. |
| `face_threshold` | `2` | Matching OneBot 11 faces required. |
| `reread_prob` | `0.8` | Trigger probability on each eligible match at or above its threshold. |
| `interrupt_prob` | `0.1` | After triggering, probability of sending the fixed Chinese text **打断！** instead of the matched content. |

Thresholds must be positive and probabilities run from 0 to 1. To try it deterministically, set `text_threshold=2`, `reread_prob=1` and `interrupt_prob=0`, then have two users send the same text.

[Development](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE). Behavior inspired by [Zhalslar/astrbot_plugin_reread](https://github.com/Zhalslar/astrbot_plugin_reread) v2.0.0.
