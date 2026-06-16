package config

var Port = "8080"

const (
	API             = "http://localhost:3000/api/" // API endpoint for fetching cars.
	MissingTemplate = "index.html"                 // Gets used if GetTemplate() doesn't find requested file.
)

// Messages, errors
const (
	WelcomeMessage        = "Starting server at "                                                // Runs on startup; [WelcomeMessage] http://localhost:8080
	SuccesfulFetchMessage = "Database updated succesfully"
	InvalidPortError      = "[!] Invalid port, must be between 2 and 65535. Defaulting to 8080." // Incase user specified a port outside of range, contains characters etc.
	InvalidTemplateError  = "[!] Couldn't find requested template: "                             // Gets used in GetTemplate() [InvalidTemplateError]index.html
	UnableToFetchError    = "[!] Couldn't fetch API! Are you sure it's running?"
)
