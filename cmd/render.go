package cmd

import (
	"fmt"
	"io"

	"github.com/Shiniese/GoStock/internal/service"
)

func renderCandidates(w io.Writer, candidates []service.Candidate, format string, fields []string) error {
	switch format {
	case "table":
		return service.WriteScreenTable(w, candidates, fields)
	case "csv":
		return service.WriteScreenCSV(w, candidates, fields)
	case "json":
		return service.WriteScreenJSON(w, candidates, fields)
	case "toon":
		return service.WriteScreenTOON(w, candidates, fields)
	default:
		return fmt.Errorf("不支持的输出格式: %s (可选 table/csv/json/toon)", format)
	}
}
