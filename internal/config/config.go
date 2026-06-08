package config

var Port string = "8080"
const API string = "http://localhost:3000/api/"

// Messages, errors
const (
WelcomeMessage string = "Starting server at " // Runs on startup; [WelcomeMessage] http://localhost:8080
InvalidPortError string = "[!] Invalid port, must be between 2 and 65535. Defaulting to 8080." // Incase user specified a port outside of range, contains characters etc.
)
