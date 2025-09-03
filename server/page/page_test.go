package page

import (
	"bytes"
	"testing"
	"time"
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

func TestNewPage(t *testing.T) {
	a, b, c := []byte("BlogPost"), []byte("2025-09-02"), []byte("body text")
	page := newPage(a, b, c)
	expected := Page{Date: time.Date(2025, time.September, 2, 0, 0, 0, 0, time.UTC), Body: c}

	if page.Date == expected.Date && bytes.Equal(page.Body, expected.Body) {
		return
	}

	t.Errorf("Desired:\n\tDate: %s\n\tBody: %s\n\nResult:\n\tDate: %s\n\tBody: %s\n", expected.Date, expected.Body, page.Date, page.Body)
}
