// Package reread 提供插件的公开构造入口。
package reread

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-reread/internal/reread"
)

// New 创建独立插件并登记其处理函数与状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	reread.Register(p)
	return p
}
