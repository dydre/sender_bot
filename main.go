package main

import "flag"
import "log"

func main() {

	t := mustToken()
	// fetcher = fetcher.New()
	// processor = processor.New()

	// consumer.Start(fetcher, processor)
}

func mustToken() string {
	token := flag.String(
		name: "token-bot-token",
		value:"",
		usage: "access token for telegram bot",
	)

	flag.Parse()

	if *token == "" {
		log.Fatal(value: "token is not specified")
	}

	return *token
}