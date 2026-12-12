package reviewui

import "testing"

func TestPatchTracksBothLineNumbersAndWraps(t *testing.T) {
	const patch = "@@ -98,3 +203,3 @@\n context\n-old\n+replacement longer than one terminal row\n context"
	lines, digits := parsePatch(patch)
	if digits != 3 || len(lines) != 5 ||
		lines[1].old != 98 || lines[1].new != 203 ||
		lines[2].old != 99 || lines[2].new != 0 ||
		lines[3].old != 0 || lines[3].new != 204 ||
		lines[4].old != 100 || lines[4].new != 205 {
		t.Fatalf("unexpected patch positions: %+v (%d digits)", lines, digits)
	}
	rows, _ := patchRows(patch, 25)
	for i, row := range rows {
		if row.mark == "+" {
			if i+1 == len(rows) || rows[i+1].mark != "↳" || rows[i+1].numbers != "" {
				t.Fatalf("wrapped addition repeated the line number or marker: %+v", rows)
			}
			return
		}
	}
	t.Fatalf("addition missing: %+v", rows)
}
