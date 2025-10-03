package bamlconfig

import "os"

func init() {
	// Set BAML environment variables before baml_client initializes
	// This init() runs when this package is imported
	if os.Getenv("BAML_LOG") == "" {
		os.Setenv("BAML_LOG", "OFF")
	}
}
