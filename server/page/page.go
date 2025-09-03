package page

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"time"
)

var PAGE_DIR = "web/pages/"
var METADATA_REGEX = "title:\\s(?<title>[a-zA-Z\\s]+)\\s*(?:(?:start:\\s(?<start>(?:[0-9]{4}\\-[0-9]{2}\\-[0-9]{2})|Present)\\s*(?:end:\\s(?<end>(?:[0-9]{4}\\-[0-9]{2}\\-[0-9]{2})|Present))|(?:.*)))[\\n\\s]*\\-\\-[\\n\\s]*(?<body>.*)"

type PageMetadata struct {
	Title string
	Start time.Time
	End   time.Time
}

type Page struct {
	Metadata PageMetadata
	Body     []byte
}

func getPageContent(title string) []byte {
	body, _ := os.ReadFile(title)

	return body
}

func separatePageData(body []byte) ([]byte, []byte, []byte, []byte) {
	regex := regexp.MustCompile(METADATA_REGEX)
	match := regex.FindSubmatch(body)

	pageTitle := match[regex.SubexpIndex("title")]
	pageStartDate := match[regex.SubexpIndex("start")]
	pageEndDate := match[regex.SubexpIndex("end")]
	pageBody := match[regex.SubexpIndex("body")]

	return pageTitle, pageStartDate, pageEndDate, pageBody
}

func newMetadata(pageTitle []byte, pageStartDate []byte, pageEndDate []byte) *PageMetadata {
	convertedTitle := string(pageTitle)
	convertedStartDate, _ := time.Parse("2006-01-02", "1900-1-1")
	if len(pageStartDate) != 0 {
		convertedStartDate, _ = time.Parse("2006-01-02", string(pageStartDate))
	}
	convertedEndDate, _ := time.Parse("2006-01-02", "1900-1-1")
	if len(pageEndDate) != 0 {
		if bytes.Equal(pageEndDate, []byte("Present")) {
			convertedEndDate, _ = time.Parse("2006-01-02", "3000-01-01")
		} else {
			convertedEndDate, _ = time.Parse("2006-01-02", string(pageEndDate))
		}
	}

	return &PageMetadata{Title: convertedTitle, Start: convertedStartDate, End: convertedEndDate}
}

func newPage(pageTitle []byte, pageStartDate []byte, pageEndDate []byte, pageBody []byte) *Page {
	return &Page{Metadata: *newMetadata(pageTitle, pageStartDate, pageEndDate), Body: pageBody}
}

func LoadPageNoMetadata(title string) *Page {
	content := getPageContent(title)
	date := []byte(time.Date(1900, time.January, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
	return newPage([]byte(title), date, date, content)
}

func LoadPage(title string) *Page {
	print("\n\n\nhere")
	print(title)
	print("\n\n\n")
	content := getPageContent(title)
	fmt.Printf("\n\n\n%s\n\n\n", content)
	pageTitle, pageStart, pageEnd, pageBody := separatePageData(content)

	return newPage(pageTitle, pageStart, pageEnd, pageBody)
}

func GetAllPagesInDirectory() *[]*Page {
	return new([]*Page)
}
