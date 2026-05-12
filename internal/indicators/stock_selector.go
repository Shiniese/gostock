package indicators

import "gostock/internal"

// 买入信号各条件的权重（满分 32 分）
// 可根据历史回测调整权重与阈值
const (
	BuyThreshold = 20 // 建议总分 >= 20 时触发买入

	buyWeightRsi6     = 3
	buyWeightKdjJ     = 3
	buyWeightCci      = 2
	buyWeightWr6      = 2
	buyWeightPsy      = 2
	buyWeightMfi      = 2
	buyWeightMacd     = 3
	buyWeightPpo      = 3
	buyWeightStochRsi = 3
	buyWeightDiAdx    = 3
	buyWeightVr       = 2
	buyWeightCr       = 2
	buyWeightBrAr     = 2
)

// calculateBuyScore 计算股票的买入评分。
//
// 该函数基于多种技术指标（如 RSI、KDJ、CCI、MACD 等）判断股票是否处于超卖状态或出现买入信号，
// 并根据预设的权重累加得分。得分越高，表示买入信号越强。
//
// 参数:
//   - ind: 股票指标数据指针，包含各类技术分析指标的最新值。
//
// 返回值:
//   - int: 累计的买入评分，分数越高代表买入建议越强。
func calculateBuyScore(ind *internal.StockIndicator) int {
	score := 0

	if ind.Rsi6 < 20 {
		score += buyWeightRsi6
	}
	if ind.Kdjj < 0 {
		score += buyWeightKdjJ
	}
	if ind.Cci < -200 {
		score += buyWeightCci
	}
	if ind.Wr6 < -95 {
		score += buyWeightWr6
	}
	if ind.Psy < 20 {
		score += buyWeightPsy
	}
	if ind.Mfi < 15 {
		score += buyWeightMfi
	}
	if ind.Macd > ind.Macds && ind.Macdh > 0 {
		score += buyWeightMacd
	}
	if ind.Ppo > ind.Ppos && ind.Ppoh > 0 {
		score += buyWeightPpo
	}
	if ind.StochrsiK < 0.2 && ind.StochrsiK > ind.StochrsiD {
		score += buyWeightStochRsi
	}
	if ind.Pdi > ind.Mdi && ind.Adx > 20 {
		score += buyWeightDiAdx
	}
	if ind.Vr < 40 {
		score += buyWeightVr
	}
	if ind.Cr < 40 {
		score += buyWeightCr
	}
	if ind.Br < 40 && ind.Ar < 50 {
		score += buyWeightBrAr
	}

	return score
}

// GuessBuy 根据K线数据判断是否建议买入，并返回对应的评分。
//
// 参数:
//
//	kline - K线数据对象，包含股票指标等信息。
//
// 返回值:
//
//	bool  - 是否建议买入。当评分大于或等于买入阈值时为 true，否则为 false。
//	int   - 计算得出的买入评分。
func GuessBuy(kline internal.Kline) (bool, int) {
	if kline.StockIndicator == nil {
		return false, 0
	}

	score := calculateBuyScore(kline.StockIndicator)

	return score >= BuyThreshold, score
}

const (
	SellThreshold = 20 // 建议总分 >= 20 时触发卖出

	sellWeightRsi6     = 3
	sellWeightKdjJK    = 3
	sellWeightCci      = 2
	sellWeightWr6      = 2
	sellWeightPsy      = 2
	sellWeightMfi      = 2
	sellWeightMacd     = 3
	sellWeightPpo      = 3
	sellWeightStochRsi = 3
	sellWeightDiAdx    = 3
	sellWeightVr       = 2
	sellWeightCr       = 2
	sellWeightBrAr     = 2
)

// calculateSellScore 计算股票的卖出评分。
// 该函数基于多种技术指标（如 RSI, KDJ, CCI, MACD 等）判断市场是否处于超买状态或出现卖出信号，
// 并累加相应的权重得分。得分越高，表示卖出信号越强。
//
// 参数:
//
//	ind - 股票指标结构体指针，包含各种技术分析指标的最新数据。
//
// 返回值:
//
//	int - 累计的卖出评分。
func calculateSellScore(ind *internal.StockIndicator) int {
	score := 0

	if ind.Rsi6 > 80 {
		score += sellWeightRsi6
	}
	if ind.Kdjj > 100 && ind.Kdjk > 80 {
		score += sellWeightKdjJK
	}
	if ind.Cci > 200 {
		score += sellWeightCci
	}
	if ind.Wr6 > -5 {
		score += sellWeightWr6
	}
	if ind.Psy > 80 {
		score += sellWeightPsy
	}
	if ind.Mfi > 85 {
		score += sellWeightMfi
	}
	if ind.Macd < ind.Macds && ind.Macdh < 0 {
		score += sellWeightMacd
	}
	if ind.Ppo < ind.Ppos && ind.Ppoh < 0 {
		score += sellWeightPpo
	}
	if ind.StochrsiK > 0.8 && ind.StochrsiK < ind.StochrsiD {
		score += sellWeightStochRsi
	}
	if ind.Mdi > ind.Pdi && ind.Adx > 20 {
		score += sellWeightDiAdx
	}
	if ind.Vr > 350 {
		score += sellWeightVr
	}
	if ind.Cr > 300 {
		score += sellWeightCr
	}
	if ind.Br > 300 && ind.Ar > 200 {
		score += sellWeightBrAr
	}

	return score
}

// GuessSell 判断是否应该卖出股票。
// 该函数基于K线数据中的股票指标计算卖出评分，并与预设的卖出阈值进行比较。
//
// 参数:
//   - kline: K线数据，包含股票的技术指标信息。
//
// 返回值:
//   - bool: 如果卖出评分大于或等于卖出阈值，则返回 true，表示建议卖出；否则返回 false。
func GuessSell(kline internal.Kline) (bool, int) {
	if kline.StockIndicator == nil {
		return false, 0
	}

	score := calculateSellScore(kline.StockIndicator)

	return score >= SellThreshold, score
}
