package inline

import "testing"

func TestCellAspectRatio(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want float64
	}{{"NaN", 0.5}, {"Inf", 0.5}, {"", 0.5}, {"0.09", 0.5}, {"2.1", 0.5}, {"0.1", 0.1}, {" 2 ", 2}} {
		t.Setenv("METCLI_CELL_ASPECT", tc.raw)
		if got := CellAspectRatio(); got != tc.want {
			t.Errorf("aspect %q = %v, want %v", tc.raw, got, tc.want)
		}
	}
}
