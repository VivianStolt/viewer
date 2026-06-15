package utils

import (
	"flag"
	"log"
	"os"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
)

func ParseFlags() {
	port := flag.String("port", "8080", "Server port")
	api := flag.String("api", "http://localhost:3000/api/", "API URL")
	flag.Parse()

	portInt, err := strconv.Atoi(*port)
	if err != nil || portInt < 2 || portInt > 65535 {
		log.Println(config.InvalidPortError)
	} else {
		config.Port = *port
	}
	config.API = *api
}

func DisplayWelcomeMessage() {
	host, err := os.Hostname()
	if err != nil {
		log.Println("[!] " + err.Error())
		log.Println(config.WelcomeMessage + ":" + config.Port)
	} else {
		log.Println(config.WelcomeMessage + "http://" + host + ":" + config.Port)
	}
	log.Println(config.APIMessage + config.API)
}
