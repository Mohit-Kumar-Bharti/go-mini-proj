package main

import (
	"context"
	"fmt"
	"time"
)

func schedule(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Println("herre is again ticker")
		case <-ctx.Done():
			fmt.Println("ctx done")
			return
		}

	}

}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 29*time.Second)
	defer cancel()

	schedule(ctx)

}
