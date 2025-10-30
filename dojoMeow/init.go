package dojoMeow

import "github.com/tandy9527/js-slot/core/game/router"

const (
	CMD_SPIN = "spin"
)

func init() {
	router.Router.Register(CMD_SPIN, router.WrapSyncHandler(Spin))
}
