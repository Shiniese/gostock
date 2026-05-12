package indicators

import (
	"testing"

	"github.com/iamjinlei/go-tart"
	"github.com/markcheno/go-talib"
)

func TestTalibMacd(t *testing.T) {
	macd, signal, hist := talib.Macd(testClose, 12, 26, 9)
	compare(t, "result, signal, hist = talib.MACD(testClose, 12, 26, 9)", macd)
	compare(t, "macd, result, hist = talib.MACD(testClose, 12, 26, 9)", signal)
	compare(t, "macd, signal, result = talib.MACD(testClose, 12, 26, 9)", hist)
}

func TestTartMacd(t *testing.T) {
	macd, signal, hist := tart.MacdArr(testClose, 12, 26, 9)
	compare(t, "result, signal, hist = talib.MACD(testClose, 12, 26, 9)", macd)
	compare(t, "macd, result, hist = talib.MACD(testClose, 12, 26, 9)", signal)
	compare(t, "macd, signal, result = talib.MACD(testClose, 12, 26, 9)", hist)
}

func TestTalibWr(t *testing.T) {
	wr6 := talib.WillR(testHigh, testLow, testClose, 6)
	wr10 := talib.WillR(testHigh, testLow, testClose, 10)
	wr14 := talib.WillR(testHigh, testLow, testClose, 14)
	compare(t, "result = talib.WILLR(testHigh, testLow, testClose, 6)", wr6)
	compare(t, "result = talib.WILLR(testHigh, testLow, testClose, 10)", wr10)
	compare(t, "result = talib.WILLR(testHigh, testLow, testClose, 14)", wr14)
}

func TestTalibDmi(t *testing.T) {
	pdi := talib.PlusDI(testHigh, testLow, testClose, 14)
	mdi := talib.MinusDI(testHigh, testLow, testClose, 14)
	dx := talib.Dx(testHigh, testLow, testClose, 14)
	adx := talib.Adx(testHigh, testLow, testClose, 6)
	adxr := talib.AdxR(testHigh, testLow, testClose, 6)
	compare(t, "result = talib.PLUS_DI(testHigh, testLow, testClose, 14)", pdi)
	compare(t, "result = talib.MINUS_DI(testHigh, testLow, testClose, 14)", mdi)
	compare(t, "result = talib.DX(testHigh, testLow, testClose, 14)", dx)
	compare(t, "result = talib.ADX(testHigh, testLow, testClose, 6)", adx)
	compare(t, "result = talib.ADXR(testHigh, testLow, testClose, 6)", adxr)
}

func TestTalibObv(t *testing.T) {
	obv := talib.Obv(testClose, testVolume)
	compare(t, "result = talib.OBV(testClose, testVolume)", obv)
}

func TestTalibSar(t *testing.T) {
	sar := talib.Sar(testHigh, testLow, 0.02, 0.2)
	compare(t, "result = talib.SAR(testHigh, testLow)", sar)
}
