package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/sfomuseum/id"
)

func main() {

	var count int

	flag.IntVar(&count, "count", 1, "The number of IDs to generate")

	flag.Parse()

	ctx := context.Background()

	pr := id.NewUUIDProvider()

	for i := 0; i < count; i++ {

		id, err := pr.NewId(ctx)

		if err != nil {
			log.Fatalf("Failed to create new ID, %v", err)
		}

		fmt.Println(id)
	}
}
