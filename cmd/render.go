package cmd

import (
	"fmt"
	"io"

	"github.com/Shiniese/GoStock/internal/service"
)

func renderCandidates(w io.Writer, candidates []service.Candidate, format string) error {
	switch format {
	case "table":
		return service.WriteScreenTable(w, candidates)
	case "csv":
		return service.WriteScreenCSV(w, candidates)
	case "json":
		return service.WriteScreenJSON(w, candidates)
	case "toon":
		return service.WriteScreenTOON(w, candidates)
	default:
		return fmt.Errorf("不支持的输出格式: %s (可选 table/csv/json/toon)", format)
	}
}
