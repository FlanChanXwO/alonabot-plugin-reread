# Message handling and configuration

Only single-segment group messages count. Direct messages, messages addressed to the bot, its own messages and commands intercepted before the raw-message handler do not count. Each adapter instance and conversation has a separate window for each message type. Triggering a reply clears all three windows in that conversation; the most recently triggered content cannot trigger again until something else does. Restarting the plugin clears this in-memory state.

## Configuration

All fields support conversation Profiles. Set these values in WebUI; see the [schema](../plugin_config_schema.json) for types and defaults.

| Field | Default | Effect |
| --- | --- | --- |
| `enabled` | `true` | Enable counting and replies. |
| `need_different` | `true` | Consecutive matches of the same type must come from different senders. Repeating alone restarts that count at one. |
| `text_threshold` | `4` | Matching text messages required. |
| `image_threshold` | `3` | Matching images required. |
| `face_threshold` | `2` | Matching OneBot 11 faces required. |
| `reread_prob` | `0.8` | Trigger probability on each eligible match at or above its threshold. |
| `interrupt_prob` | `0.1` | After triggering, probability of sending the fixed Chinese text **打断！** instead of the matched content. |

Thresholds must be positive. Probabilities range from 0 to 1.

[Installation and quick test](../README.md) · [AlonaBot documentation](https://alonabot.github.io/)
