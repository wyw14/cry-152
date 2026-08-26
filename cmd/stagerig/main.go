package main

import (
	"github.com/wyw14/cry-152/internal/api"
	"github.com/wyw14/cry-152/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	address := os.Getenv("STAGERIG_ADDR")
	if address == "" {
		address = "127.0.0.1:21252"
	}
	runtime := service.NewRuntime("stagerig-events.jsonl")
	server := api.NewServer(runtime)
	log.Printf("diagnostics %v %v %d", CmdCapability(), CmdLabels(), CmdScore())
	log.Printf("stagerig listening on %s", address)
	if err := http.ListenAndServe(address, server.Router()); err != nil {
		log.Fatal(err)
	}
}
