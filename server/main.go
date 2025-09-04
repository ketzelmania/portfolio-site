package main

import (
	"bytes"
	"log"
	"main/page"
	"net/http"
	"os"
	"sort"
	"text/template"
	"time"
)

var TEMPLATES = template.Must(template.ParseFiles("web/index.html", "web/templates/blog.html", "web/templates/blogItem.html"))

var BLOG_DIRECTORIES = []string{
	"projects",
	"experience",
	"blog",
}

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

func prepareBlogItem(data *BlogPageData) []byte {
	buffer := new(bytes.Buffer)
	TEMPLATES.ExecuteTemplate(buffer, "blogItem.html", data)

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
	entries, _ := os.ReadDir(directory)

	var items []*BlogPageData

	for _, entry := range entries {
		path := directory + "/" + entry.Name()
		page := page.LoadPage(path)
		data := generateBlogPageData(path, page)

		items = append(items, data)
	}

	return prepareBlogPage(items)
}

func handler(writer http.ResponseWriter, request *http.Request) {
	title := request.URL.Path

	if title == "/projects" {
		out := prepareBlogPageForDirectory(page.PAGE_DIR + "projects")
		TEMPLATES.ExecuteTemplate(writer, "index.html", BlogPageData{Body: out})
	} else {
		if title == "/" {
			title = "home"
		} else if title == "/projects" {
			title = "projects/index.html"
		} else if title == "/experience" {
			title = "experience/index.html"
		}

		page := page.LoadPageNoMetadata(page.PAGE_DIR + title + ".html")
		TEMPLATES.ExecuteTemplate(writer, "index.html", page)
	}
}

func main() {
	print("start\n")
	http.HandleFunc("/", handler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
