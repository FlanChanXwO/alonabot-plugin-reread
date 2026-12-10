// Package reread 管理按账号、会话与消息类型隔离的复读窗口。
package reread

import (
	"bytes"
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
)

const repetitionPriority int32 = -10 // 复读触发后不再交给普通关键词回复。

type window struct {
	fingerprint, sender string
	count               int
}
type session struct {
	windows map[string]window
	last    string
}
type repeater struct {
	mu       sync.Mutex // 保护会话窗口与发出前的占位，发送失败也不自动重发。
	sessions map[string]*session
}

// Register 登记当前插件的事件、命令与独立实例状态。
func Register(p *sdk.Plugin) {
	r := &repeater{sessions: make(map[string]*session)}
	p.Raw().ID("reread.message").Priority(repetitionPriority).Permission(permission.Anyone).Handle(r.handle)
}

func (r *repeater) handle(c *sdk.MessageContext) error {
	payload := c.Event().Payload.(*message.CreatedPayload)
	if !c.Config().Bool("enabled") || !c.IsGroup() || payload.ToMe || len(payload.Chain) != 1 || c.Event().Actor == nil || c.Event().Actor.ExternalUserID == c.Event().AccountID {
		return nil
	}
	segment := payload.Chain[0]
	category, fingerprint := "", ""
	var imageBytes []byte
	switch value := segment.(type) {
	case message.TextSegment:
		category, fingerprint = "text", value.Text
	case message.ImageSegment:
		category = "image"
		// 入站令牌会变化；只缓存固定大小的内容指纹，避免每个群长期持有整张图片。
		reader, err := media.Open(c, value.Source)
		if err != nil {
			return err
		}
		imageBytes, err = io.ReadAll(reader)
		if err = errors.Join(err, reader.Close()); err != nil {
			return err
		}
		fingerprint = fmt.Sprintf("%x", sha512.Sum512(imageBytes))
	case message.ExtensionSegment:
		if value.AdapterID != "onebot11" || value.Name != "onebot11.face" || value.Version != 1 {
			return nil
		}
		var face struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(value.PayloadJSON), &face); err != nil {
			return fmt.Errorf("decode face: %w", err)
		}
		category, fingerprint = "face", face.ID
	default:
		return nil
	}
	// 以类型前缀区分文字与图片内容，窗口只保留最近连续相同内容。
	fingerprint = category + ":" + fingerprint
	threshold := c.Config().Int(category + "_threshold")
	if threshold < 1 || c.Config().Float("reread_prob") < 0 || c.Config().Float("reread_prob") > 1 || c.Config().Float("interrupt_prob") < 0 || c.Config().Float("interrupt_prob") > 1 {
		return errors.New("repetition thresholds must be positive and probabilities must be between zero and one")
	}
	key := c.Event().AdapterInstanceID + "/" + c.Event().Session
	r.mu.Lock()
	s := r.sessions[key]
	if s == nil {
		s = &session{windows: make(map[string]window)}
		r.sessions[key] = s
	}
	w := s.windows[category]
	user := c.Event().Actor.ExternalUserID
	if w.fingerprint != fingerprint || c.Config().Bool("need_different") && w.sender == user {
		w.count = 0
	}
	w.fingerprint, w.sender, w.count = fingerprint, user, min(w.count+1, int(threshold))
	s.windows[category] = w
	if int64(w.count) < threshold || s.last == fingerprint || rand.Float64() >= c.Config().Float("reread_prob") {
		r.mu.Unlock()
		return nil
	}
	s.last, s.windows = fingerprint, make(map[string]window)
	interrupt := rand.Float64() < c.Config().Float("interrupt_prob")
	r.mu.Unlock()
	c.StopPropagation()
	if interrupt {
		return c.Reply(c.T("reread.interrupt"))
	}
	if category == "image" {
		ref, err := media.Upload(c, bytes.NewReader(imageBytes), "")
		if err != nil {
			return err
		}
		segment = message.Image(ref.Source())
	}
	_, err := c.Send(segment)
	return err
}
