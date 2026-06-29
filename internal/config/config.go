package config

// Defaults, can be overwritten on startup with flags.
var (
	Port = "8080"
	API  = "http://localhost:3000/api/" // API endpoint for fetching cars.
)

// Messages, errors
const (
	WelcomeMessage        = "Starting server at " // Runs on startup; [WelcomeMessage] http://localhost:8080
	APIMessage            = "API: "
	SuccesfulFetchMessage = "Database updated succesfully"
	InvalidPortError      = "[!] Invalid port, must be between 2 and 65535. Defaulting to 8080." // Incase user specified a port outside of range, contains characters etc.
	InvalidTemplateError  = "[!] Invalid/duplicate template(s): "
	UnableToFetchError    = "[!] Couldn't fetch API! Are you sure it's running?"
	Error500Message       = "Oops! Something went wrong in our end!"
)
