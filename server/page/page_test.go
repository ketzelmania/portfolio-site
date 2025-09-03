package page

import (
	"bytes"
	"testing"
	"time"
)

func TestSeparatePageData_FullDate(t *testing.T) {
	pageContent := []byte("--\ntitle: BlogPost\nstart: 2025-09-02\nend: Present\n--\nbody text")
	w, x, y, z := []byte("BlogPost"), []byte("2025-09-02"), []byte("Present"), []byte("body text")
	rw, rx, ry, rz := separatePageData(pageContent)

	if bytes.Equal(w, rw) && bytes.Equal(x, rx) && bytes.Equal(y, ry) && bytes.Equal(z, rz) {
		return
	}

	t.Errorf("Desired:\n\t%s\n\t%s\n\t%s\n\t%s\n\nResult:\n\t%s\n\t%s\n\t%s\n\t%s", w, x, y, z, rw, rx, ry, rz)
}

func TestSeparatePageData_NoDate(t *testing.T) {
	pageContent := []byte("--\ntitle: BlogPost\n--\nbody text")
	w, x, y, z := []byte("BlogPost"), []byte(""), []byte(""), []byte("body text")
	rw, rx, ry, rz := separatePageData(pageContent)

	if bytes.Equal(w, rw) && bytes.Equal(x, rx) && bytes.Equal(y, ry) && bytes.Equal(z, rz) {
		return
	}

	t.Errorf("Desired:\n\t%s\n\t%s\n\t%s\n\t%s\n\nResult:\n\t%s\n\t%s\n\t%s\n\t%s", w, x, y, z, rw, rx, ry, rz)
}

func TestNewPage(t *testing.T) {
	a, b, c, d := []byte("BlogPost"), []byte("2025-09-02"), []byte("Present"), []byte("body text")
	page := newPage(a, b, c, d)

	metadata := PageMetadata{"BlogPost", time.Date(2025, time.September, 2, 0, 0, 0, 0, time.UTC), time.Date(3000, time.January, 1, 0, 0, 0, 0, time.UTC)}
	expected := Page{metadata, []byte("body text")}

	if bytes.Equal(page.Body, expected.Body) &&
		page.Metadata.Start == expected.Metadata.Start &&
		page.Metadata.End == expected.Metadata.End &&
		page.Metadata.Title == expected.Metadata.Title {
		return
	}

	t.Errorf(
		"Desired:\n\tTitle: %s\n\tStart: %s\n\tEnd: %s\n\tBody: %s\n\nResult:\n\tTitle: %s\n\tStart: %s\n\tEnd: %s\n\tBody: %s\n",
		expected.Metadata.Title,
		expected.Metadata.Start,
		expected.Metadata.End,
		expected.Body,
		page.Metadata.Title,
		page.Metadata.Start,
		page.Metadata.End,
		page.Body,
	)
}
