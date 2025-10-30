package dojoMeow

import (
	"math/rand"
	"strconv"

	"github.com/tandy9527/js-slot/core"
	"github.com/tandy9527/js-slot/core/game"
	"github.com/tandy9527/js-util/logger"
	"github.com/tandy9527/js-util/tools/randEx"
)

func Spin(user *core.User, gameinfo *game.GameInfo, msg core.Message) core.GameResult {
	bet := msg.GetInt64("bet")

	dev_mode := msg.GetInt("mode_dev") // 0:正常模式 1:其他调试模式
	logger.Infof("bet: %d, dev_mode: %d", bet, dev_mode)
	//   主游戏，单局数据
	mg_info := ExTumbleResult{
		TumbleResult: game.TumbleResult{
			LineSymbol: make([]int, 10),
			LineCount:  make([]int, 10),
			LineWin:    make([]int64, 10),
		},
	}

	reelSymbols := GenerateReelSymbols(gameinfo, dev_mode, false)
	// 主游戏符号
	//tumbleResult["reel_symbols"] = reelSymbols

	preWinTrigger := checkPreHit(gameinfo, false)
	if preWinTrigger || dev_mode == DEV_MODE_MG_HIT_REEL_TWO || dev_mode == DEV_MODE_MG_HIT_REEL_THREE {
		pre_reel := [3]int{0, 0, 0}
		// reel 是列-随机 1 2列，symbol 是符号
		var reel = []int{}
		switch dev_mode {
		case DEV_MODE_MG_HIT_REEL_TWO:
			reel = []int{1, 2}
		case DEV_MODE_MG_HIT_REEL_THREE:
			reel = []int{0, 1, 2}
		default:
			reel = getPreHitReels(gameinfo, false)
		}
		symbol := getPreHitSymbols(gameinfo, false)
		for r := range reel {
			for i := range reelSymbols[reel[r]] {
				reelSymbols[reel[r]][i] = symbol
			}
			pre_reel[r] = 1
		}
		//   预中
		mg_info.PreReel = pre_reel
	}
	_, bonusWin, bv := checkBonusSymbols(gameinfo, reelSymbols, bet, false)
	// // 检查赔付线
	paylineWins := checkPaylines(reelSymbols, bet)
	// line_result := []any{}

	// 计算赔付线总奖金
	logger.Infof("paylineWins: %v", paylineWins)
	mgWin := int64(0)
	for _, paylineWin := range paylineWins {
		mgWin += paylineWin.WinAmount
		mg_info.TumbleResult.LineSymbol[paylineWin.PaylineIndex] = 1
		mg_info.TumbleResult.LineCount[paylineWin.PaylineIndex] = paylineWin.Count
		mg_info.TumbleResult.LineWin[paylineWin.PaylineIndex] = paylineWin.WinAmount
	}

	// mg_result["payline_wins"] = line_result

	mgWin += bonusWin
	// mg_result["totalPaylineWin"] = totalPaylineWin
	// mg_result["bonusWin"] = bonusWin
	// mg_result["ScoreSymbol"] = bv
	totalwin := mgWin
	mg_info.TumbleSymbol = reelSymbols
	mg_info.ScoreSymbol = bv
	mg_info.Win = mgWin

	mgr := game.MGResult[ExTumbleResult]{}
	mgr.MGTumbleList = append(mgr.MGTumbleList, mg_info)
	r := game.SlotResult[ExTumbleResult, ExTumbleResult]{
		MGResult: mgr,
	}
	if mgWin == 0 && isTriggerFG(gameinfo) || dev_mode == DEV_MODE_TRIGGER_FG {
		fg, free_game_win := FreeGame(gameinfo, bet, dev_mode)
		totalwin += free_game_win
		r.FGResult = fg
	}

	r.TotalWin = totalwin
	//result["slot_result"] = r

	return core.GameResult{
		Data: r,
		Win:  totalwin,
	}
}

func FreeGame(gameinfo *game.GameInfo, totalBet int64, dev_mode int) (game.FGResult[ExTumbleResult], int64) {
	// fg_result := map[string]any{}

	fgr := game.FGResult[ExTumbleResult]{}

	var totaBnWin int64
	// FG 保底
	_, bureau := randEx.GetResultByWeight([]int{5, 6, 7, 8}, []int{50, 50, 50, 50})
	lessThanBet := true
	// tumbleResult := make([]any, FG_SPIN_COUNT)
	for count := 1; count <= FG_SPIN_COUNT; count++ {
		round_fg_result := map[string]any{}
		fgtr := ExTumbleResult{}
		// 生成卷轴符号（免费游戏可使用不同的卷轴集）
		reelSymbols := GenerateReelSymbols(gameinfo, dev_mode, true)
		// round_fg_result["BoardSymbols"] = reelSymbols
		// fgtr.TumbleSymbol = reelSymbols
		// 预中玩法
		preWinTrigger := checkPreHit(gameinfo, true)
		if preWinTrigger || dev_mode == DEV_MODE_FG_HIT_REEL_ONE || dev_mode == DEV_MODE_FG_HIT_REEL_TWO || dev_mode == DEV_MODE_FG_HIT_REEL_THREE {
			var reel = []int{}
			switch dev_mode {
			case DEV_MODE_FG_HIT_REEL_ONE:
				reel = []int{0}
			case DEV_MODE_FG_HIT_REEL_TWO:
				reel = []int{1}
			case DEV_MODE_FG_HIT_REEL_THREE:
				reel = []int{2}
			default:
				reel = getPreHitReels(gameinfo, true)
			}
			//reel = getPreHitReels(gameinfo, true)
			symbol := getPreHitSymbols(gameinfo, true)
			pre_reel := [3]int{0, 0, 0}
			for r := range reel {
				for i := range reelSymbols[reel[r]] {
					reelSymbols[reel[r]][i] = symbol
				}
				pre_reel[r] = 1
				round_fg_result["pre_reel"] = pre_reel
				fgtr.PreReel = pre_reel
			}
			if bureau == count && lessThanBet {
				// 记录免费游戏保底触发次数
				bnCount := 5
				for reel := 0; reel < len(reelSymbols); reel++ {
					for row := 0; row < len(reelSymbols[reel]); row++ {
						if reelSymbols[reel][row] == BN {
							continue
						}
						reelSymbols[reel][row] = BN
						bnCount--
						if bnCount == 0 {
							break
						}
					}
					if bnCount == 0 {
						break
					}
				}
			}

			// 检查奖金符号
			_, bonusWin, bv := checkBonusSymbols(gameinfo, reelSymbols, totalBet, true)
			// round_fg_result["bonusWin"] = bonusWin
			// round_fg_result["ScoreSymbol"] = bv
			// fg_result[strconv.Itoa(count)] = round_fg_result
			totaBnWin += bonusWin
			// 检查FG奖金是否大于等于投注-是否触发保底机制
			if int64(totaBnWin) >= totalBet {
				lessThanBet = false
			}

			fgtr.Win = bonusWin
			fgtr.ScoreSymbol = bv
			fgtr.TumbleSymbol = reelSymbols
		}
		// tumbleResult[count-1] = round_fg_result
		fgr.FGTumbleList = append(fgr.FGTumbleList, fgtr)
	}
	// fg_result["TumbleResult"] = tumbleResult
	// fg_result["FreeWin"] = totaBnWin
	// fg_result["FGSpinCount"] = FG_SPIN_COUNT
	fgr.FreeWin = totaBnWin
	return fgr, totaBnWin
}

func GenerateReelSymbols(gameinfo *game.GameInfo, dev_mode int, isFreeGame bool) [][]int {
	if dev_mode != DEV_MODE_NONE && !isFreeGame {
		logger.Infof("dev_mode: %d", dev_mode)
		switch dev_mode {
		case DEV_MODE_BIG_WIN:
			return game.GS.GetIntMatrix("dev_mode_data", "big_win")
		case DEV_MODE_MEGA_WIN:
			return game.GS.GetIntMatrix("dev_mode_data", "mega_win")
		case DEV_MODE_SUPER_WIN:
			return game.GS.GetIntMatrix("dev_mode_data", "super_win")
		case DEV_MODE_MAX_WIN:
			return game.GS.GetIntMatrix("dev_mode_data", "max_win")
		}
	}
	reelSymbols := [][]int{}
	reelMap := gameinfo.GetIntSliceMap("reel_info", gameType(isFreeGame), "reel_symbol")
	reel_shape := game.GS.GetIntSlice("reel_shape")
	for reel, length := range reel_shape {
		tempSyml := reelMap[strconv.Itoa(reel)]
		if len(tempSyml) < length {
			continue
		}
		// 随机起点
		startPos := rand.Intn(len(tempSyml))
		// 创建一个长度为 length 的 slice
		symbols := make([]int, length)
		// 首尾衔接取符号
		for j := 0; j < length; j++ {
			pos := (startPos + j) % len(tempSyml)
			symbol := tempSyml[pos]
			if isFreeGame && tempSyml[pos] != BN {
				symbol = NN
			}
			symbols[j] = symbol
		}
		reelSymbols = append(reelSymbols, symbols)

	}
	return reelSymbols
}
