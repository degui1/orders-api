package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/degui1/orders-api/application"
)

func main() {
	app := application.New(application.LoadConfig())

	// It will listen to an interruption, and them will provide an "cancel" method to us to handle te interruption
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	err := app.Start(ctx)

	if err != nil {
		fmt.Println("failed to start app:", err)
	}
}
