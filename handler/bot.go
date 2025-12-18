package handler

import (
	"compress/gzip"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Config struct {
	TelegramToken string
	AdminUserID   int64
	MySQLHost     string
	MySQLPort     string
	MySQLUser     string
	MySQLPassword string
	MySQLDatabase string
	BackupHour    int
	BackupMinute  int
	Timezone      string
}

type Scheduler interface {
	Start() error
	Stop()
	UpdateSchedule(hour, minute int) error
	GetSchedule() string
}

type Bot struct {
	api       *tgbotapi.BotAPI
	config    *Config
	scheduler Scheduler
}

func InitBot(cfg interface{}) (*Bot, Scheduler, error) {
	// Convert config to handler.Config
	config := convertConfig(cfg)

	// Create bot API
	bot, err := tgbotapi.NewBotAPI(config.TelegramToken)
	if err != nil {
		return nil, nil, fmt.Errorf("gagal membuat bot: %v", err)
	}

	bot.Debug = false
	log.Printf("✅ Bot berhasil login sebagai @%s", bot.Self.UserName)

	// Create bot instance
	b := &Bot{
		api:    bot,
		config: config,
	}

	// Create scheduler
	scheduler := newScheduler(config.BackupHour, config.BackupMinute, b.PerformScheduledBackup)
	b.scheduler = scheduler

	return b, scheduler, nil
}

func convertConfig(cfg interface{}) *Config {
	// Type assertion for config
	type ConfigInterface interface {
		GetTelegramToken() string
		GetAdminUserID() int64
		GetMySQLHost() string
		GetMySQLPort() string
		GetMySQLUser() string
		GetMySQLPassword() string
		GetMySQLDatabase() string
		GetBackupHour() int
		GetBackupMinute() int
		GetTimezone() string
	}

	if c, ok := cfg.(ConfigInterface); ok {
		return &Config{
			TelegramToken: c.GetTelegramToken(),
			AdminUserID:   c.GetAdminUserID(),
			MySQLHost:     c.GetMySQLHost(),
			MySQLPort:     c.GetMySQLPort(),
			MySQLUser:     c.GetMySQLUser(),
			MySQLPassword: c.GetMySQLPassword(),
			MySQLDatabase: c.GetMySQLDatabase(),
			BackupHour:    c.GetBackupHour(),
			BackupMinute:  c.GetBackupMinute(),
			Timezone:      c.GetTimezone(),
		}
	}

	// Fallback: try direct conversion
	return cfg.(*Config)
}

func (b *Bot) isAdmin(userID int64) bool {
	return userID == b.config.AdminUserID
}

func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func (b *Bot) newDocument(chatID int64, filename string) tgbotapi.DocumentConfig {
	return tgbotapi.NewDocument(chatID, tgbotapi.FilePath(filename))
}

func (b *Bot) checkDatabase() error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
		b.config.MySQLUser,
		b.config.MySQLPassword,
		b.config.MySQLHost,
		b.config.MySQLPort,
		b.config.MySQLDatabase,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("gagal connect ke database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("database tidak merespon: %v", err)
	}

	return nil
}

func (b *Bot) createBackup() (string, error) {
	filename := "database.sql.gz"

	log.Println("🔄 Memulai backup database...")

	// Create mysqldump command
	args := []string{
		fmt.Sprintf("-h%s", b.config.MySQLHost),
		fmt.Sprintf("-P%s", b.config.MySQLPort),
		fmt.Sprintf("-u%s", b.config.MySQLUser),
		fmt.Sprintf("-p%s", b.config.MySQLPassword),
		"--single-transaction",
		"--quick",
		"--lock-tables=false",
		b.config.MySQLDatabase,
	}

	cmd := exec.Command("mysqldump", args...)

	// Get stdout pipe
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("gagal membuat pipe: %v", err)
	}

	// Create output file
	outFile, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("gagal membuat file: %v", err)
	}
	defer outFile.Close()

	// Create gzip writer
	gzWriter := gzip.NewWriter(outFile)
	defer gzWriter.Close()

	// Start mysqldump
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("gagal menjalankan mysqldump: %v", err)
	}

	// Copy mysqldump output to gzip writer
	buf := make([]byte, 1024*1024) // 1MB buffer
	for {
		n, err := stdout.Read(buf)
		if n > 0 {
			if _, writeErr := gzWriter.Write(buf[:n]); writeErr != nil {
				return "", fmt.Errorf("gagal menulis ke gzip: %v", writeErr)
			}
		}
		if err != nil {
			break
		}
	}

	// Wait for mysqldump to finish
	if err := cmd.Wait(); err != nil {
		return "", fmt.Errorf("mysqldump error: %v", err)
	}

	// Close gzip writer to flush
	if err := gzWriter.Close(); err != nil {
		return "", fmt.Errorf("gagal menutup gzip: %v", err)
	}

	// Get file size
	fileInfo, err := os.Stat(filename)
	if err != nil {
		return "", fmt.Errorf("gagal membaca info file: %v", err)
	}

	log.Printf("✅ Backup berhasil! Ukuran: %.2f MB", float64(fileInfo.Size())/(1024*1024))

	return filename, nil
}

func (b *Bot) deleteBackupFile(filename string) error {
	if err := os.Remove(filename); err != nil {
		return fmt.Errorf("gagal menghapus file: %v", err)
	}
	log.Printf("🗑️ File %s berhasil dihapus dari server", filename)
	return nil
}

func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Println("🚀 Bot siap menerima perintah...")

	for update := range updates {
		if update.Message == nil {
			continue
		}

		// Check if user is admin
		if !b.isAdmin(update.Message.From.ID) {
			b.sendMessage(update.Message.Chat.ID, "❌ Maaf, hanya admin yang dapat menggunakan bot ini.")
			continue
		}

		// Handle commands
		if !update.Message.IsCommand() {
			continue
		}

		cmd := update.Message.Command()
		args := strings.Fields(update.Message.CommandArguments())

		log.Printf("📨 Command dari @%s: /%s %v", update.Message.From.UserName, cmd, args)

		switch cmd {
		case "status":
			b.HandleStatus(update.Message.Chat.ID)
		case "cekjadwal":
			b.HandleCekJadwal(update.Message.Chat.ID)
		case "aturbackup":
			b.HandleAturBackup(update.Message.Chat.ID, args)
		case "backupsekarang":
			b.HandleBackupSekarang(update.Message.Chat.ID)
		case "start", "help":
			helpMsg := "🤖 <b>MySQL Backup Bot</b>\n\n" +
				"<b>Perintah yang tersedia:</b>\n\n" +
				"/status - Status bot & database\n" +
				"/backupsekarang - Backup manual\n" +
				"/cekjadwal - Lihat jadwal backup\n" +
				"/aturbackup &lt;menit&gt; &lt;jam&gt; - Atur jadwal\n\n" +
				"<b>Contoh:</b>\n" +
				"/aturbackup 30 02 → Backup jam 02:30"
			b.sendMessage(update.Message.Chat.ID, helpMsg)
		default:
			b.sendMessage(update.Message.Chat.ID, "❌ Perintah tidak dikenal. Gunakan /help untuk melihat perintah.")
		}
	}
}
