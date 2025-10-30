package dojoMeow

// PaylineWin 表示中奖的赔付线
type PaylineWin struct {
	PaylineIndex int   // 赔付线索引，对应C_PayLine数组中的位置
	Symbol       int   // 中奖符号ID，如M1、M2、WD等
	Count        int   // 连续符号数量，3-5个符号的连续排列
	WinAmount    int64 // 奖金金额，根据符号和数量从赔付表计算得出
}

// BonusSymbol 表示卷轴上的奖金符号
type BonusSymbol struct {
	Reel   int   // 卷轴位置，0-2表示第1-3个卷轴
	Row    int   // 行位置，0-3表示第1-4行
	Symbol int   // 符号ID，固定为BN(17)
	Value  int64 // 奖金值，随机生成的奖金金额
}
