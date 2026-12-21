package inline

import (
	"math"
	"os"
	"strconv"
	"strings"
)

func CellAspectRatio() float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv("METCLI_CELL_ASPECT")), 64)
	if err == nil && value >= 0.1 && value <= 2 {
		return value
	}
	return 0.5
}

func EstimateRows(cols, width, height int, cellAspect float64) int {
	if cols <= 0 || width <= 0 || height <= 0 {
		return 0
	}
	aspect := float64(height) / float64(width)
	return max(1, int(math.Round(float64(cols)*aspect*cellAspect)))
}
