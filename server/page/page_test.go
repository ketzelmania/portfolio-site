package page

import (
	"bytes"
	"testing"
)

func TestSeparatePageData_FullDate(t *testing.T) {
	pageContent := []byte("--\ntype: BlogPost\ndate: 2025-09-02\n--\nbody text")
	x, y, z := []byte("BlogPost"), []byte("2025-09-02"), []byte("body text")
	rx, ry, rz := separatePageData(pageContent)

	if bytes.Equal(x, rx) && bytes.Equal(y, ry) && bytes.Equal(z, rz) {
		return
	}

	t.Errorf("Desired:\n\t%s\n\t%s\n\t%s\n\nResult:\n\t%s\n\t%s\n\t%s", x, y, z, rx, ry, rz)
}

func TestSeparatePageData_NoDate(t *testing.T) {
	pageContent := []byte("--\ntype: BlogPost\n--\nbody text")
	x, y, z := []byte("BlogPost"), []byte(""), []byte("body text")
	rx, ry, rz := separatePageData(pageContent)

	if bytes.Equal(x, rx) && bytes.Equal(y, ry) && bytes.Equal(z, rz) {
		return
	}

	t.Errorf("Desired:\n\t%s\n\t%s\n\t%s\n\nResult:\n\t%s\n\t%s\n\t%s", x, y, z, rx, ry, rz)
}
