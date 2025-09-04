package main

import (
	"bytes"
	"log"
	"main/page"
	"net/http"
	"os"
	"sort"
	"strings"
	"text/template"
	"time"
)

var TEMPLATES = template.Must(template.ParseFiles("web/index.html", "web/templates/blog.html", "web/templates/blogItem.html"))

var BLOG_DIRECTORIES = []string{
	"projects",
	"experience",
	"blog",
}

var cachedBlogPagesByDirectory = map[string][]byte{}

type BlogPageData struct {
	Path      string
	Title     string
	StartTime string
	EndTime   string
	Body      []byte
}

type BlogEntries struct {
	Body []byte
}

func generateBlogPageData(path string, page *page.Page) *BlogPageData {
	title := page.Metadata.Title
	startTime := page.Metadata.Start.Format("2006-01")
	endTime := page.Metadata.End.Format("2006-01")
	body := page.Body

	if page.Metadata.End == time.Date(3000, time.January, 1, 0, 0, 0, 0, time.UTC) {
		endTime = "Present"
	}

	return &BlogPageData{
		Path:      path,
		Title:     title,
		StartTime: startTime,
		EndTime:   endTime,
		Body:      body,
	}
}

func generateBlogPageDataFromConverted(
	path, title, startTime, endTime string, body []byte,
) *BlogPageData {
	return &BlogPageData{
		Path:      path,
		Title:     title,
		StartTime: startTime,
		EndTime:   endTime,
		Body:      body,
	}
}

func prepareBlogItem(data *BlogPageData) []byte {
	print(data.Path)
	print("\n")

	fixedPath := strings.Replace(strings.Replace(data.Path, page.PAGE_DIR, "", 1), ".html", "", 1)

	templatePageData := generateBlogPageDataFromConverted(
		fixedPath,
		data.Title,
		data.StartTime,
		data.EndTime,
		data.Body,
	)

	buffer := new(bytes.Buffer)
	TEMPLATES.ExecuteTemplate(buffer, "blogItem.html", templatePageData)

	return buffer.Bytes()
}

func prepareBlogPage(items []*BlogPageData) []byte {
	sort.Slice(items, func(i, j int) bool {
		a := items[i]
		b := items[j]

		aTime, _ := time.Parse("2006-01", a.StartTime)
		bTime, _ := time.Parse("2006-01", b.StartTime)

		return aTime.After(bTime)
	})

	// fmt.Printf("%s", items)

	buffer := new(bytes.Buffer)

	for _, data := range items {
		item := prepareBlogItem(data)
		buffer.Write(item)
	}

	pageBuffer := new(bytes.Buffer)
	TEMPLATES.ExecuteTemplate(pageBuffer, "blog.html", BlogEntries{Body: buffer.Bytes()})

	return pageBuffer.Bytes()
}

func prepareBlogPageForDirectory(directory string) []byte {
	if cachedBlogPagesByDirectory[directory] != nil {
		return cachedBlogPagesByDirectory[directory]
	}

	entries, _ := os.ReadDir(directory)

	var items []*BlogPageData

	for _, entry := range entries {
		path := directory + "/" + entry.Name()
		page := page.LoadPage(path)
		data := generateBlogPageData(path, page)

		items = append(items, data)
	}

	cachedBlogPagesByDirectory[directory] = prepareBlogPage(items)

	return cachedBlogPagesByDirectory[directory]
}

func handler(writer http.ResponseWriter, request *http.Request) {
	title := request.URL.Path

	for _, directory := range BLOG_DIRECTORIES {
		if title == "/"+directory {
			out := prepareBlogPageForDirectory(page.PAGE_DIR + directory)
			TEMPLATES.ExecuteTemplate(writer, "index.html", BlogPageData{Body: out})

			return
		} else if len(title) >= len(directory)+1 && title[:len(directory)+1] == "/"+directory {
			page := page.LoadPage(page.PAGE_DIR + title + ".html")
			TEMPLATES.ExecuteTemplate(writer, "index.html", BlogPageData{Body: page.Body})

			return
		}
	}

	if title == "/" {
		title = "home"
	} else if title == "/experience" {
		title = "experience/index.html"
	}

	if title[:1] == "/" {
		title = strings.Replace(title, "/", "", 1)
	}

	page := page.LoadPageNoMetadata(page.PAGE_DIR + title + ".html")
	TEMPLATES.ExecuteTemplate(writer, "index.html", page)
}

func main() {
	print("start\n")
	http.HandleFunc("/", handler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
