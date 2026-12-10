package reread

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

type face struct {
	ID string `json:"id"`
}

// TestRepetition 通过公开 New 与真实 Core 验证类型隔离、去重和入站图片上传。
//
// 参数：
//   - t：当前测试，用于创建隔离 Core 并报告断言失败。
func TestRepetition(t *testing.T) {
	p := New()
	h := plugintest.New(t).Plugin(p).Config(p, `{"text_threshold":2,"image_threshold":2,"face_threshold":2,"reread_prob":1,"interrupt_prob":0}`).Adapter("onebot11", adapter.Extension[face]("onebot11.face", 1)).Start()
	a, b := plugintest.User{ID: "alice"}, plugintest.User{ID: "bob"}
	chat := plugintest.Group("repeat")
	h.Text(chat, a, "hello")
	h.Text(chat, b, "hello").RequireReply(t, "hello")
	if got := h.Text(chat, a, "hello"); len(got.Sends) != 0 {
		t.Fatalf("duplicate repetition: %+v", got)
	}
	h.Text(plugintest.Group("other"), b, "separate")
	if got := h.Text(chat, a, "separate"); len(got.Sends) != 0 {
		t.Fatalf("cross-chat count: %+v", got)
	}
	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	for i, user := range []plugintest.User{a, b} {
		media := h.Fixture(plugintest.InstanceID, user.ID, plugintest.Media{Data: imageBytes.Bytes(), MIME: "image/png"})
		got := h.Message(chat, user, message.Image(media))
		if i == 1 && (len(got.Sends) != 1 || len(got.Sends[0].Media) != 1 || !bytes.Equal(got.Sends[0].Media[0].Data, imageBytes.Bytes())) {
			t.Fatalf("image repetition: %+v", got)
		}
	}
	segment := message.ExtensionSegment{AdapterID: "onebot11", Name: "onebot11.face", Version: 1, PayloadJSON: `{"id":"1"}`}
	h.Message(chat, a, segment)
	if got := h.Message(chat, b, segment); len(got.Sends) != 1 || len(got.Sends[0].Chain) != 1 || got.Sends[0].Chain[0] != segment {
		t.Fatalf("face repetition: %+v", got)
	}
}
