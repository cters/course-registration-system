package main

import (
	"fmt"
	"log"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/initialize"
)

func main() {
	r, port := initialize.Run()
	addr := fmt.Sprintf(":%s", port)
	log.Printf("agent-service listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
