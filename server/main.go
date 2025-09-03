package main

import (
	"log"
	"net/http"
	"portfolio/page"
	"text/template"
)

var PAGE_DIR = "web/pages/"

// var TEMPLATE = template.Must(template.ParseFiles("web/index.html"))
var METADATA_REGEX = "type:\\s(?<type>[a-zA-Z]+)\\s*(?:(?:date:\\s(?<date>[0-9]{4}\\-[0-9]{2}\\-[0-9]{2}))|(?:.*))[\\n\\s]*\\-\\-[\\n\\s]*(?<body>.*)"

func handler(writer http.ResponseWriter, request *http.Request) {
	title := request.URL.Path
	page := page.LoadPage(title)

	//TEMPLATE.ExecuteTemplate(writer, "index.html", page)
	t, _ := template.ParseFiles("web/index.html")
	t.Execute(writer, page)
}

func main() {
	http.HandleFunc("/", handler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
