package main

import (
	"log"
	"notificationservice/internal/app"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 1. Create the NotificationService app
	apiApp := app.NewNotificationServiceApp()

	// 2. Start the app (starts workers + HTTP server)
	go apiApp.Start()
	log.Println("🚀 NotificationService is running...")

	// 3. Graceful shutdown on SIGINT/SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("⚠️ Shutting down NotificationService...")
	apiApp.Stop()
}
