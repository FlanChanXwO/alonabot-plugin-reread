// Package reread 按群聊统计重复的单段消息，在达到阈值时复读或打断。
package reread

import (
	"bytes"
	"context"
	"crypto/sha512"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/adapter/format"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/rule"
)

const (
	repetitionPriority int32 = -10 // 先于默认优先级的消息处理器统计复读。
	textCategory             = "text"
	imageCategory            = "image"
	faceCategory             = "face"
	oneBot11                 = adapter.Namespace("onebot11")
)

// face 只读取参与指纹计算的表情编号，复读时保留完整原始片段。
type face struct {
	ID string `json:"id"`
}

var faceFormat = format.Define[face](oneBot11).Name(faceCategory)

// window 记录该类型最近的内容、发送者与连续次数。
type window struct {
	fingerprint string
	sender      string
	count       int
}

// session 为群内各消息类型单独计数，复读或打断时一起清空。
type session struct {
	windows map[string]window
	last    string // 上一次取得发送资格的指纹，即使实际发送失败也不回退。
}

// repeatState 管理单个插件实例的群聊窗口。
type repeatState struct {
	mu       sync.Mutex // 同时保护窗口更新与发送资格，媒体读写不持锁。
	sessions map[string]*session
}

// candidate 保存一次消息匹配所需的指纹和发送所需的原始内容。
type candidate struct {
	category    string
	fingerprint string
	segment     message.Segment // 文本和表情直接重发原片段。
	image       []byte          // 仅在当前调用内保留图片字节，发送前重新上传。
}

// New 创建复读插件，为其登记普通群消息的兜底处理器。
//
// 返回已注册的插件；每次调用都分配独立的计数窗口。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	state := &repeatState{sessions: make(map[string]*session)}
	p.OnMessage().ID("reread.message").Priority(repetitionPriority).
		Permission(permission.Anyone).Rule(rule.NotCommand()).Handle(func(c *sdk.MessageContext) error {
		return handleMessage(c, state)
	})
	return p
}

// handleMessage 从单段群消息推进计数，取得发送资格后停止传播并复读或打断。
//
// 参数：
//   - c：SDK 的消息上下文，提供本次事件、会话配置与发信接口。
//   - state：当前插件实例的计数状态。
//
// 忽略或成功处理时返回 nil；指纹读取、配置校验或发送失败时返回错误。
func handleMessage(c *sdk.MessageContext, state *repeatState) error {
	event := c.Event()
	payload := event.Payload.(*message.CreatedPayload)
	cfg := c.Config()
	if !cfg.Bool("enabled") || !c.IsGroup() || payload.ToMe || len(payload.Chain) != 1 || event.Actor == nil || event.Actor.ExternalUserID == event.AccountID {
		return nil
	}

	item, err := identify(c, payload.Chain[0])
	if err != nil || item.category == "" {
		return err
	}
	key := event.AdapterInstanceID + "/" + event.Session
	trigger, interrupt, err := state.reserve(key, event.Actor.ExternalUserID, item, cfg)
	if err != nil || !trigger {
		return err
	}
	c.StopPropagation()
	if interrupt {
		return c.Reply("打断！")
	}
	if item.category == imageCategory {
		ref, err := media.Upload(c, bytes.NewReader(item.image), "")
		if err != nil {
			return err
		}
		item.segment = message.Image(ref.Source())
	}
	_, err = c.Send(item.segment)
	return err
}

// identify 提取文本、图片内容或 OneBot 11 表情的匹配指纹。
//
// 参数：
//   - ctx：本次消息上下文，提供入站图片的受管媒体访问权限。
//   - segment：消息中唯一的片段。
//
// 返回候选内容；不支持的片段返回零值，图片读取或表情解码失败时返回错误。
func identify(ctx context.Context, segment message.Segment) (candidate, error) {
	item := candidate{segment: segment}
	switch value := segment.(type) {
	case message.TextSegment:
		item.category, item.fingerprint = textCategory, value.Text
	case message.ImageSegment:
		reader, err := media.Open(ctx, value.Source)
		if err != nil {
			return candidate{}, err
		}
		data, err := io.ReadAll(reader)
		if err = errors.Join(err, reader.Close()); err != nil {
			return candidate{}, err
		}
		item.category, item.fingerprint, item.image = imageCategory, fmt.Sprintf("%x", sha512.Sum512(data)), data
	case message.ExtensionSegment:
		key := faceFormat.Key()
		if value.AdapterID != oneBot11.AdapterID() || value.Name != key.Name || value.Version != key.Version {
			return candidate{}, nil
		}
		payload, err := faceFormat.Decode(value)
		if err != nil {
			return candidate{}, fmt.Errorf("decode face: %w", err)
		}
		item.category, item.fingerprint = faceCategory, payload.ID
	default:
		return candidate{}, nil
	}
	item.fingerprint = item.category + ":" + item.fingerprint
	return item, nil
}

// reserve 更新指定会话的窗口，在锁内完成去重和本次发送占位。
//
// 参数：
//   - key、sender：适配器实例和会话组成的键，以及当前发送者 ID。
//   - item：已识别的消息类型与指纹，不将媒体字节写入窗口。
//   - cfg：本次会话生效的阈值、概率和发送者规则。
//
// 前两个返回值依次表示是否触发，以及触发后是否改为打断。配置无效时返回错误且不改变窗口。
func (r *repeatState) reserve(key, sender string, item candidate, cfg config.Config) (trigger, interrupt bool, err error) {
	threshold := cfg.Int(item.category + "_threshold")
	probability, interruptProbability := cfg.Float("reread_prob"), cfg.Float("interrupt_prob")
	if threshold < 1 || probability < 0 || probability > 1 || interruptProbability < 0 || interruptProbability > 1 {
		return false, false, errors.New("repetition thresholds must be positive and probabilities must be between zero and one")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	group := r.sessions[key]
	if group == nil {
		group = &session{windows: make(map[string]window)}
		r.sessions[key] = group
	}
	w := group.windows[item.category]
	if w.fingerprint != item.fingerprint || cfg.Bool("need_different") && w.sender == sender {
		w.count = 0
	}
	w.fingerprint, w.sender, w.count = item.fingerprint, sender, min(w.count+1, int(threshold))
	group.windows[item.category] = w
	if int64(w.count) < threshold || group.last == item.fingerprint || rand.Float64() >= probability {
		return false, false, nil
	}
	group.last, group.windows = item.fingerprint, make(map[string]window)
	return true, rand.Float64() < interruptProbability, nil
}
