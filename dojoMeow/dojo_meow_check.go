package dojoMeow

import (
	"strconv"

	"github.com/tandy9527/js-slot/core/game"
)

// CheckBonusSymbols 检查奖金符号并计算奖金奖励
func checkBonusSymbols(gameinfo *game.GameInfo, reelSymbols [][]int, totalBet int64, is_free_game bool) ([]BonusSymbol, int64, []int64) {
	// 先计算BN符号数量
	bonusCount := 0
	bn_symbols := []BonusSymbol{}
	bv := []int64{}
	for reel := 0; reel < len(reelSymbols); reel++ {
		for row := 0; row < len(reelSymbols[reel]); row++ {
			if reelSymbols[reel][row] == BN {
				bonusCount++
				multiple := getBNPrizeMultiple(gameinfo, is_free_game)
				bonusValue := int64(multiple * float64(totalBet))
				bn_symbols = append(bn_symbols, BonusSymbol{
					Reel:   reel,
					Row:    row,
					Symbol: BN,
					Value:  bonusValue,
				})
				bv = append(bv, bonusValue)
			}
		}
	}

	// 只有≥5个BN符号时才计算奖金
	if bonusCount < BN_WIN_COUNT {
		return []BonusSymbol{}, 0, bv
	}
	//fmt.Printf("奖金符号数量:%d,===%d\n", len(bnPositions), bonusCount)
	// 计算奖金
	var bonusSymbols []BonusSymbol
	var totalBonusWin int64

	for _, bn := range bn_symbols {
		totalBonusWin += bn.Value
		// multiple := float64(getBNPrizeMultiple(gameinfo, is_free_game))
		// totalMultiple += multiple
		// bonusValue := multiple * float64(totalBet)
		// bonusSymbols = append(bonusSymbols, BonusSymbol{
		// 	Reel:   pos.reel,
		// 	Row:    pos.row,
		// 	Symbol: BN,
		// 	Value:  int64(bonusValue),
		// })
		//totalBonusWin += int64(bonusValue)
	}
	//fmt.Println("奖金符号:", totalBonusWin)
	// totalBonusWin = int64(totalMultiple * float64(totalBet))
	return bonusSymbols, totalBonusWin, bv
}

func checkPaylines(reelSymbols [][]int, totalBet int64) []PaylineWin {
	var paylineWins []PaylineWin

	for paylineIndex, payline := range game.GS.GetIntMatrix("line_data") {

		// 沿赔付线提取符号
		symbols := make([]int, len(payline))
		for col, row := range payline {
			if col < len(reelSymbols) && row < len(reelSymbols[col]) {
				symbols[col] = reelSymbols[col][row]
			}
		}
		// 检查中奖组合（从左到右，连续）
		lineWin := checkPaylineWin(symbols, totalBet)
		if lineWin.WinAmount > 0 {
			lineWin.PaylineIndex = paylineIndex
			paylineWins = append(paylineWins, lineWin)
		}
	}

	return paylineWins
}

// checkPaylineWin 检查单条赔付线的中奖组合
func checkPaylineWin(symbols []int, totalBet int64) PaylineWin {
	if len(symbols) == 0 {
		return PaylineWin{}
	}

	// 找到第一个非百搭符号来确定基础符号
	baseSymbol := symbols[0]
	for _, symbol := range symbols {
		if symbol != WD {
			baseSymbol = symbol
			break
		}
	}

	// 计算连续匹配的符号（包括百搭）
	count := 0
	for _, symbol := range symbols {
		if symbol == baseSymbol || symbol == WD {
			count++
		} else {
			break
		}
	}

	// 检查是否有中奖组合（3个以上符号）
	if count >= PAY_LINE_COUNT {
		// 从赔付表获取奖金 - 修复索引错误
		if paytable, exists := game.GS.GetIntSliceMap("odds")[strconv.Itoa(baseSymbol)]; exists && count <= len(paytable) {
			//
			winAmount := int64(paytable[count]) * totalBet
			return PaylineWin{
				PaylineIndex: -1, // 将由调用者设置
				Symbol:       baseSymbol,
				Count:        count,
				WinAmount:    winAmount,
			}
		}
	}

	return PaylineWin{}
}
