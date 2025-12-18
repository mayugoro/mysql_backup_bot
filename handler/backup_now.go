package handler

import (
	"fmt"
	"log"
	"time"
)

func (b *Bot) HandleBackupSekarang(chatID int64) {
	b.sendMessage(chatID, "🔄 Memulai backup database...")

	// Create backup
	filename, err := b.createBackup()
	if err != nil {
		b.sendMessage(chatID, fmt.Sprintf("❌ Backup gagal: %v", err))
		return
	}

	// Send file to Telegram
	if err := b.sendBackupFile(chatID, filename); err != nil {
		b.sendMessage(chatID, fmt.Sprintf("❌ Gagal mengirim file: %v", err))
		return
	}

	// Delete file from server
	if err := b.deleteBackupFile(filename); err != nil {
		log.Printf("Warning: %v", err)
	}

	b.sendMessage(chatID, "✅ Backup selesai dan file telah dikirim!")
}

func (b *Bot) PerformScheduledBackup() {
	log.Println("⏰ Menjalankan backup terjadwal...")

	// Create backup
	filename, err := b.createBackup()
	if err != nil {
		log.Printf("❌ Backup gagal: %v", err)
		b.sendMessage(b.config.AdminUserID, fmt.Sprintf("❌ Backup terjadwal gagal: %v", err))
		return
	}

	// Send file to admin
	if err := b.sendBackupFile(b.config.AdminUserID, filename); err != nil {
		log.Printf("❌ Gagal mengirim file: %v", err)
		b.sendMessage(b.config.AdminUserID, fmt.Sprintf("❌ Gagal mengirim backup: %v", err))
		return
	}

	// Delete file from server
	if err := b.deleteBackupFile(filename); err != nil {
		log.Printf("Warning: %v", err)
	}

	log.Println("✅ Backup terjadwal selesai!")
}

func (b *Bot) sendBackupFile(chatID int64, filename string) error {
	doc := b.newDocument(chatID, filename)
	doc.Caption = fmt.Sprintf(
		"✅ Backup berhasil!\n\n"+
			"📅 Waktu: %s\n"+
			"🗄️ Database: %s",
		time.Now().Format("02/01/2006 15:04:05 WIB"),
		b.config.MySQLDatabase,
	)

	if _, err := b.api.Send(doc); err != nil {
		return err
	}
	return nil
}
