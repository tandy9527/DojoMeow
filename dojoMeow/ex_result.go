package dojoMeow

import "github.com/tandy9527/js-slot/core/game"

type ExTumbleResult struct {
	game.TumbleResult
	PreReel     [3]int  `json:"PreReel"` //  预中 【1，0，1】 表示第一列预中，第二列不预中，第三列预中
	ScoreSymbol []int64 `json:"ScoreSymbol"`
}
