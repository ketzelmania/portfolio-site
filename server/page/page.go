package page

import (
	"os"
	"regexp"
	"time"
)

// var TEMPLATE = template.Must(template.ParseFiles("web/index.html"))

var PAGE_DIR = "web/pages/"
var METADATA_REGEX = "type:\\s(?<type>[a-zA-Z]+)\\s*(?:(?:date:\\s(?<date>[0-9]{4}\\-[0-9]{2}\\-[0-9]{2}))|(?:.*))[\\n\\s]*\\-\\-[\\n\\s]*(?<body>.*)"

type Page struct {
	Date time.Time
	Body []byte
}

func getFilePathFromTitle(title string) string {
	if title == "/" {
		title = "home"
	} else if title == "/projects" {
		title = "projects/index"
	} else if title == "/experience" {
		title = "experience/index"
	}
	return PAGE_DIR + title + ".html"
}

func getPageBody(title string) []byte {
	filename := getFilePathFromTitle(title)
	body, _ := os.ReadFile(filename)

	return body
}

func separatePageData(body []byte) ([]byte, []byte, []byte) {
	regex := regexp.MustCompile(METADATA_REGEX)
	match := regex.FindSubmatch(body)

	pageType := match[regex.SubexpIndex("type")]
	pageDate := match[regex.SubexpIndex("date")]
	pageBody := match[regex.SubexpIndex("body")]

	return pageType, pageDate, pageBody
}

func newPage(pageType []byte, pageDate []byte, pageBody []byte) *Page {
	var convertedDate time.Time
	if len(pageDate) == 0 {
		convertedDate, _ = time.Parse("2006-01-02", "1900-1-1")
	} else {
		convertedDate, _ = time.Parse("2006-01-02", string(pageDate))
	}

	return &Page{Date: convertedDate, Body: pageBody}
}

func LoadPage(title string) *Page {
	body := getPageBody(title)
	pageType, pageDate, pageBody := separatePageData(body)

	return newPage(pageType, pageDate, pageBody)
}

func GetAllPagesInDirectory() *[]*Page {
	return new([]*Page)
}
