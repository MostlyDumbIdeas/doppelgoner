package main

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func Version() string {
	return version
}

func FullVersion() string {
	return version + " (" + commit + ") built " + buildDate
}
