package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"uuid"

	"github.com/sfomuseum/id"
)

func main() {

	var count int
	var provider_uri string
	
	flag.IntVar(&count, "count", 1, "The number of IDs to generate")
	flag.StringVar(&provider_uri, "provider-uri", "uuid://", "...")
	
	flag.Parse()

	ctx := context.Background()
	
	pr, err := id.NewProvider[uuid.UUID](ctx, provider_uri)

	if err != nil {
		log.Fatalf("Failed to create new provider, %v", err)
	}

	for i := 0; i< count; i++ {

		id, err := pr.NewId(ctx)

		if err != nil {
			log.Fatalf("Failed to create new ID, %v", err)			
		}

		fmt.Println(id)
	}
}
