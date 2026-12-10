// Command checkwebhook checks, before a release, that the alert webhook named
// in a config file accepts a POST.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"

	"example.com/go-mini/internal/transport"
)

func main() {
	config := flag.String("config", "webhook.conf", "path of the webhook config file")
	flag.Parse()

	res, err := transport.CheckWebhook(context.Background(), *config, os.LookupEnv)
	if errors.Is(err, transport.ErrWebhookTimeout) {
		log.Fatalf("webhook check: no answer in time, is the receiver up? %v", err)
	}
	if err != nil {
		log.Fatalf("webhook check: %v", err)
	}
	log.Printf("webhook check: status %d", res.Status)
}
