package db

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type IndicatorRow struct {
	Code         string  `gorm:"primaryKey;column:code;not null"`
	Date         string  `gorm:"primaryKey;column:date;not null"`
	MACD         float64 `gorm:"column:macd"`
	MACDS        float64 `gorm:"column:macds"`
	MACDH        float64 `gorm:"column:macdh"`
	KDJK         float64 `gorm:"column:kdjk"`
	KDJD         float64 `gorm:"column:kdjd"`
	KDJJ         float64 `gorm:"column:kdjj"`
	BOLLUB       float64 `gorm:"column:boll_ub"`
	BOLL         float64 `gorm:"column:boll"`
	BOLLLB       float64 `gorm:"column:boll_lb"`
	TRIX         float64 `gorm:"column:trix"`
	TRIX20SMA    float64 `gorm:"column:trix_20_sma"`
	TEMA         float64 `gorm:"column:tema"`
	CR           float64 `gorm:"column:cr"`
	CRMA1        float64 `gorm:"column:cr_ma1"`
	CRMA2        float64 `gorm:"column:cr_ma2"`
	CRMA3        float64 `gorm:"column:cr_ma3"`
	RSI          float64 `gorm:"column:rsi"`
	RSI6         float64 `gorm:"column:rsi6"`
	RSI12        float64 `gorm:"column:rsi12"`
	RSI24        float64 `gorm:"column:rsi24"`
	VR           float64 `gorm:"column:vr"`
	VR6SMA       float64 `gorm:"column:vr_6_sma"`
	ROC          float64 `gorm:"column:roc"`
	ROCMA        float64 `gorm:"column:rocma"`
	ROCEMA       float64 `gorm:"column:rocema"`
	PDI          float64 `gorm:"column:pdi"`
	MDI          float64 `gorm:"column:mdi"`
	DX           float64 `gorm:"column:dx"`
	ADX          float64 `gorm:"column:adx"`
	ADXR         float64 `gorm:"column:adxr"`
	WR6          float64 `gorm:"column:wr_6"`
	WR10         float64 `gorm:"column:wr_10"`
	WR14         float64 `gorm:"column:wr_14"`
	CCI          float64 `gorm:"column:cci"`
	CCI84        float64 `gorm:"column:cci_84"`
	TR           float64 `gorm:"column:tr"`
	ATR          float64 `gorm:"column:atr"`
	DMA          float64 `gorm:"column:dma"`
	DMA10SMA     float64 `gorm:"column:dma_10_sma"`
	OBV          float64 `gorm:"column:obv"`
	SAR          float64 `gorm:"column:sar"`
	PSY          float64 `gorm:"column:psy"`
	PSYMA        float64 `gorm:"column:psyma"`
	BR           float64 `gorm:"column:br"`
	AR           float64 `gorm:"column:ar"`
	EMV          float64 `gorm:"column:emv"`
	EMVA         float64 `gorm:"column:emva"`
	BIAS         float64 `gorm:"column:bias"`
	BIAS12       float64 `gorm:"column:bias_12"`
	BIAS24       float64 `gorm:"column:bias_24"`
	MFI          float64 `gorm:"column:mfi"`
	MFISMA       float64 `gorm:"column:mfisma"`
	VWMA         float64 `gorm:"column:vwma"`
	MVWMA        float64 `gorm:"column:mvwma"`
	PPO          float64 `gorm:"column:ppo"`
	PPOS         float64 `gorm:"column:ppos"`
	PPOH         float64 `gorm:"column:ppoh"`
	WT1          float64 `gorm:"column:wt1"`
	WT2          float64 `gorm:"column:wt2"`
	SupertrendUB float64 `gorm:"column:supertrend_ub"`
	Supertrend   float64 `gorm:"column:supertrend"`
	SupertrendLB float64 `gorm:"column:supertrend_lb"`
	DPO          float64 `gorm:"column:dpo"`
	MADPO        float64 `gorm:"column:madpo"`
	VHF          float64 `gorm:"column:vhf"`
	RVI          float64 `gorm:"column:rvi"`
	RVIS         float64 `gorm:"column:rvis"`
	FI           float64 `gorm:"column:fi"`
	Force2       float64 `gorm:"column:force_2"`
	Force13      float64 `gorm:"column:force_13"`
	ENEUE        float64 `gorm:"column:ene_ue"`
	ENE          float64 `gorm:"column:ene"`
	ENELE        float64 `gorm:"column:ene_le"`
	VOL5         float64 `gorm:"column:vol5"`
	VOL10        float64 `gorm:"column:vol10"`
	MA20         float64 `gorm:"column:ma20"`
	MA200        float64 `gorm:"column:ma200"`
	MA5          float64 `gorm:"column:ma5"`
	MA10         float64 `gorm:"column:ma10"`
	MA30         float64 `gorm:"column:ma30"`
	MA60         float64 `gorm:"column:ma60"`
	EXPMA12      float64 `gorm:"column:expma12"`
	EXPMA50      float64 `gorm:"column:expma50"`
	OBVMA        float64 `gorm:"column:obv_ma"`
	BBI          float64 `gorm:"column:bbi"`
	StochRSIK    float64 `gorm:"column:stochrsi_k"`
	StochRSID    float64 `gorm:"column:stochrsi_d"`
	BuyScore     int     `gorm:"column:buy_score;not null;default:0"`
	SellScore    int     `gorm:"column:sell_score;not null;default:0"`
	Advice       string  `gorm:"column:advice;not null;default:''"`
}

type IndicatorsDAO struct {
	db *gorm.DB
}

func NewIndicatorsDAO(db *gorm.DB) *IndicatorsDAO {
	return &IndicatorsDAO{db: db}
}

func (d *IndicatorsDAO) BulkUpsert(period Period, rows []IndicatorRow) error {
	if len(rows) == 0 {
		return nil
	}
	batchSize := 10
	tx := d.db.Table(period.IndicatorsTable()).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}, {Name: "date"}},
		UpdateAll: true,
	})
	return tx.CreateInBatches(&rows, batchSize).Error
}

func (d *IndicatorsDAO) GetRow(code, date string, period Period) (*IndicatorRow, error) {
	var row IndicatorRow
	err := d.db.Table(period.IndicatorsTable()).
		Where("code = ? AND date = ?", code, date).
		First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (d *IndicatorsDAO) GetHistory(code string, period Period, from, to string) ([]IndicatorRow, error) {
	query := d.db.Table(period.IndicatorsTable()).
		Where("code = ?", code).
		Order("date ASC")

	if from != "" {
		query = query.Where("date >= ?", from)
	}
	if to != "" {
		query = query.Where("date <= ?", to)
	}

	var rows []IndicatorRow
	err := query.Find(&rows).Error
	return rows, err
}

func (d *IndicatorsDAO) DistinctCodes(period Period) ([]string, error) {
	var codes []string
	err := d.db.Table(period.IndicatorsTable()).
		Select("DISTINCT code").
		Order("code ASC").
		Pluck("code", &codes).Error
	return codes, err
}

func (d *IndicatorsDAO) GetLatestWithPrev(code string, period Period) (*IndicatorRow, *IndicatorRow, error) {
	var rows []IndicatorRow
	err := d.db.Table(period.IndicatorsTable()).
		Where("code = ?", code).
		Order("date DESC").
		Limit(2).
		Find(&rows).Error
	if err != nil {
		return nil, nil, err
	}

	// Sort by date ASC
	if len(rows) == 2 && rows[0].Date > rows[1].Date {
		rows[0], rows[1] = rows[1], rows[0]
	}

	switch len(rows) {
	case 0:
		return nil, nil, nil
	case 1:
		return &rows[0], nil, nil
	default:
		return &rows[1], &rows[0], nil
	}
}

func (d *IndicatorsDAO) Count(period Period, code string) (int64, error) {
	var count int64
	query := d.db.Table(period.IndicatorsTable())
	if code != "" {
		query = query.Where("code = ?", code)
	}
	err := query.Count(&count).Error
	return count, err
}

func (d *IndicatorsDAO) GetLatestDate(code string, period Period) (*string, error) {
	var date *string
	err := d.db.Table(period.IndicatorsTable()).
		Select("MAX(date)").
		Where("code = ?", code).
		Row().
		Scan(&date)
	if err != nil {
		return nil, err
	}
	return date, nil
}

func (d *IndicatorsDAO) GetLatestDateAll(period Period) (*string, error) {
	var date *string
	err := d.db.Table(period.IndicatorsTable()).
		Select("MAX(date)").
		Row().
		Scan(&date)
	if err != nil {
		return nil, err
	}
	return date, nil
}
