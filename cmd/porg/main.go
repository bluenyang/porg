package main

import (
	"log"

	"github.com/bluenyang/porg/internal/wire"
)

func main() {
	srv := wire.NewServer(":5432")
	log.Panicln("porg listening on port 5432")
	if err := srv.Listen(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
