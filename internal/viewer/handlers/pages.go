package handlers

import (
	"html/template"
	"net/http"
)

var index =  template.Must(template.ParseFiles("./web/template/index.html"))
const PORT = ":8080"

func Run() error {
	// var fileServer = http.FileServer(http.Dir("../static"))
	router := http.NewServeMux()
	router.HandleFunc("/", handleIndex)
	return nil
}

func handleIndex(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.Error(writer, "Not found", http.StatusNotFound)
		return
	}
	if err := index.Execute(writer, nil);err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
}

