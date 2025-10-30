package dojoMeow

import (
	"github.com/tandy9527/js-slot/core/game"
	"github.com/tandy9527/js-util/tools/randEx"
)

func gameType(isFreeGame bool) string {
	if isFreeGame {
		return "FG"
	}
	return "MG"
}

// 是否触发FG
func isTriggerFG(gameinfo *game.GameInfo) bool {
	yes := gameinfo.GetInt("fg_trigger", "yes")
	total := gameinfo.GetInt("fg_trigger", "total")
	return randEx.GetResultByGate([]int{yes, total})
}

// 是否触发预中
func checkPreHit(gameinfo *game.GameInfo, isFreeGame bool) bool {
	yes := gameinfo.GetInt("reel_info", gameType(isFreeGame), "pre_hit", "trigger_weight", "yes")
	total := gameinfo.GetInt("reel_info", gameType(isFreeGame), "pre_hit", "trigger_weight", "total")
	return randEx.GetResultByGate([]int{yes, total})
}

// GetPreHit 获取预中玩法列
func getPreHitReels(gameinfo *game.GameInfo, isFreeGame bool) []int {
	reel := gameinfo.GetIntSlice("reel_info", gameType(isFreeGame), "pre_hit", "pre_hit_reel_count", "reel")
	weight := gameinfo.GetIntSlice("reel_info", gameType(isFreeGame), "pre_hit", "pre_hit_reel_count", "weight")
	_, reel_count := randEx.GetResultByWeight(reel, weight)
	if reel_count == 3 {
		return []int{0, 1, 2}
	}
	if reel_count == 1 && !isFreeGame { // MG 模式没有预中1列的情况
		return []int{}
	}
	// 2列
	reel2 := gameinfo.GetIntMatrix("reel_info", gameType(isFreeGame), "pre_hit", "pre_hit_reel_info", "2", "reel")
	weight2 := gameinfo.GetIntSlice("reel_info", gameType(isFreeGame), "pre_hit", "pre_hit_reel_info", "2", "weight")
	idx := randEx.GetIndexByWeight(weight2)
	return reel2[idx]
}

// 预中玩法符号
func getPreHitSymbols(gameinfo *game.GameInfo, isFreeGame bool) int {
	symbols := gameinfo.GetIntSlice("reel_info", gameType(isFreeGame), "pre_hit", "pre_hit_symbol_weight", "symbol")
	weight := gameinfo.GetIntSlice("reel_info", gameType(isFreeGame), "pre_hit", "pre_hit_symbol_weight", "weight")
	_, symbol := randEx.GetResultByWeight(symbols, weight)
	return symbol
}

func getBNPrizeMultiple(gameinfo *game.GameInfo, isFreeGame bool) float64 {
	mult_list := gameinfo.GetFloatSlice("reel_info", gameType(isFreeGame), "bn_prize", "multiple")
	weight_list := gameinfo.GetIntSlice("reel_info", gameType(isFreeGame), "bn_prize", "weight")
	idx := randEx.GetIndexByWeight(weight_list)
	multiple := mult_list[idx]
	return multiple
}
