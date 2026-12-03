// Command string writes string IDs, one per line, to standard output.
//
// Usage: string [-provider-uri URI] [-pool-uri URI] [-count N]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/sfomuseum/id"
)

func main() {

	var provider_uri string
	var pool_uri string
	var count int

	flag.StringVar(&provider_uri, "provider-uri", "uuid://", "")
	flag.StringVar(&pool_uri, "pool-uri", "", "")
	flag.IntVar(&count, "count", 1, "The number of IDs to generate")

	flag.Parse()

	ctx := context.Background()

	pr, err := id.NewPooledProvider[string](ctx, provider_uri, pool_uri)

	if err != nil {
		log.Fatal(err)
	}

	defer pr.Close()

	for i := 0; i < count; i++ {

		id, err := pr.NewId(ctx)

		if err != nil {
			log.Fatalf("Failed to create new ID, %v", err)
		}

		fmt.Println(id)
	}
}
