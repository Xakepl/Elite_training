package main

import "os"

func main() {
	path := os.Getenv("TASK_FILE")
	if path == "" {
		path = "tasks.json"
	}

}
