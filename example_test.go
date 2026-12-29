package skiptherest_test

import (
	"context"
	"fmt"
	"log"

	skiptherest "github.com/LaunchYay/skip-the-rest-go"
)

// What a tool costs for seven people, and where that was seen.
func ExampleClient_Cost() {
	var client skiptherest.Client
	cost, err := client.Cost(context.Background(), "calendly", 7, skiptherest.Monthly)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cost.Name, cost.Price.Says)
	for _, source := range cost.Price.SeenAt {
		fmt.Println("seen on", source.Seen, "at", source.Page)
	}
}
