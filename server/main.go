package main

import (
	"log"
	"net/http"
	"os"
	"text/template"
)

var PAGE_DIR = "web/pages/"

//var TEMPLATE = template.Must(template.ParseFiles("web/index.html"))

type Page struct {
	Title string
	Body  []byte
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

func loadPage(title string) *Page {
	filename := getFilePathFromTitle(title)
	body, _ := os.ReadFile(filename)

	return &Page{Title: title, Body: body}
}

func handler(writer http.ResponseWriter, request *http.Request) {
	title := request.URL.Path
	page := loadPage(title)

	//TEMPLATE.ExecuteTemplate(writer, "index.html", page)
	t, _ := template.ParseFiles("web/index.html")
	t.Execute(writer, page)
}

func main() {
	http.HandleFunc("/", handler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
