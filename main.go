package main

import (
	"log"
	"mysql-backup-bot/handler"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.Println("🚀 Memulai MySQL Backup Bot...")

	// Load configuration
	config := LoadConfig()

	// Check database connection
	log.Println("🔌 Memeriksa koneksi database...")
	if err := CheckDatabaseConnection(config); err != nil {
		log.Printf("⚠️ Warning: %v", err)
	} else {
		log.Println("✅ Database terhubung")
	}

	// Initialize bot
	bot, scheduler, err := handler.InitBot(config)
	if err != nil {
		log.Fatal("❌ Gagal inisialisasi bot:", err)
	}

	// Start scheduler
	if err := scheduler.Start(); err != nil {
		log.Fatal("❌ Gagal memulai scheduler:", err)
	}

	// Start bot in goroutine
	go bot.Start()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	log.Println("✅ Bot berjalan... Tekan Ctrl+C untuk berhenti")
	<-sigChan

	log.Println("\n🛑 Menghentikan bot...")
	scheduler.Stop()
	log.Println("👋 Bot dihentikan")
}
