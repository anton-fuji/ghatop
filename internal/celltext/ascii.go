// Package celltext shares character classification between layout and rendering.
package celltext

// PrintableASCII reports whether each byte occupies exactly one terminal cell
// under the default width policy. Check the whole line before slicing: a
// combining mark may follow an ASCII base.
func PrintableASCII(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] < ' ' || line[i] > '~' {
			return false
		}
	}
	return true
}
