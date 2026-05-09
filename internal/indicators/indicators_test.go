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
