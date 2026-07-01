package utils

import (
	"flag"
	"log"
	"os"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
)

func ParseFlags() {
	port := flag.String("port", config.Port, "Server port")
	api := flag.String("api", config.API, "API URL")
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

