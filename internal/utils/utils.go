package utils

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func ParsePort(port *string) {
	if len(os.Args) < 2 {
		return
	}

	portInt, err := strconv.Atoi(os.Args[1])
	if err != nil || portInt < 2 || portInt > 65535 {
		log.Println(config.InvalidPortError)
		return
	}

	*port = os.Args[1]
}

func DisplayWelcomeMessage() {
	host, err := os.Hostname()
	if err != nil {
		log.Println("[!] " + err.Error())
		log.Println(config.WelcomeMessage + ":" + config.Port)
		return
	}

	log.Println(config.WelcomeMessage + "http://" + host + ":" + config.Port)
}

func GetTemplate(page string) *template.Template {
	tmpl, err := template.ParseFiles("../../web/template/" + page)
	if err != nil {
		log.Println(config.InvalidTemplateError + page)
		return GetTemplate(config.MissingTemplate)
	}
	template.Must(tmpl.ParseGlob("../../web/template/components/*.html"))
	template.Must(tmpl.ParseGlob("../../web/static/image/*.svg"))

	return tmpl
}

func ErrorWhileFetching(page models.PageData, w http.ResponseWriter) {
	page.ErrorMessage = "Failed to fetch from API"
	w.WriteHeader(http.StatusInternalServerError)
	GetTemplate("index.html").Execute(w, page)
}
