package dojoMeow

// 符号id
const (
	M1 = iota + 10
	M2
	M3
	M4
	M5
	M6
	WD
	BN
	NN = -1 // 空符号
)

// 连线赔付表 - 索引对应符号数量
var C_Paytable = map[int][]int{
	WD: {0, 0, 200},
	M1: {0, 0, 100},
	M2: {0, 0, 50},
	M3: {0, 0, 10},
	M4: {0, 0, 5},
	M5: {0, 0, 3},
	M6: {0, 0, 2},
}

var Wilds = []int{WD}
var C_Wild_Sub = []int{M1, M2, M3, M4, M5, M6}
var C_LineSymbol = []int{WD, M1, M2, M3, M4, M5, M6}

const (
	C_BET_LINE     = 10 //  默认下注线
	PAY_LINE_COUNT = 3  //  连线赔付线数量
	FG_SPIN_COUNT  = 8  //  免费游戏旋转次数
	BN_WIN_COUNT   = 5  //  奖金符号数量大于等于BN_WIN_COUNT才奖励
)

// 盘面3x4x3 第一列3行，第2列4行，第3列3行
var C_Shape = []int{3, 4, 3}

const (
	DEV_MODE_NONE              = iota
	DEV_MODE_MG_HIT_REEL_TWO   //# 主游戏预中列数为2
	DEV_MODE_MG_HIT_REEL_THREE //# 主游戏预中列数为3
	DEV_MODE_TRIGGER_FG        //# 触发FG游戏
	DEV_MODE_FG_HIT_REEL_ONE   //# FG游戏预中列数为1
	DEV_MODE_FG_HIT_REEL_TWO   //# FG游戏预中列数为2
	DEV_MODE_FG_HIT_REEL_THREE //# FG游戏预中列数为3
	DEV_MODE_BIG_WIN           //# 大赢
	DEV_MODE_MEGA_WIN          //# 巨赢
	DEV_MODE_SUPER_WIN         //# 超级赢
	DEV_MODE_MAX_WIN           // # 引导大赢              # 预中列数为2,3,1,2,3
)

// 调试赢
var DEV_MODE_WIN = []int{DEV_MODE_BIG_WIN, DEV_MODE_MEGA_WIN, DEV_MODE_SUPER_WIN, DEV_MODE_MAX_WIN}
