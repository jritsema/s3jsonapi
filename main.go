package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jritsema/gotoolbox"
	"github.com/jritsema/gotoolbox/web"
	"github.com/rs/cors"
)

func main() {

	//exit process immediately upon sigterm
	handleSigTerms()

	//create s3 client
	s3Client = getClient()

	mux := http.NewServeMux()
	mux.Handle("/", web.Action(handler))
	h := cors.AllowAll().Handler(mux)
	port := gotoolbox.GetEnvWithDefault("PORT", "8080")
	log.Println("listening on http://localhost:" + port)
	log.Panic(http.ListenAndServe(":"+port, h))
}

func handleSigTerms() {
	c := make(chan os.Signal)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println("received SIGTERM, exiting")
		os.Exit(1)
	}()
}
