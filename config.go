package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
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

func LoadConfig() *Config {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	adminID, err := strconv.ParseInt(os.Getenv("ADMIN_USER_ID"), 10, 64)
	if err != nil {
		log.Fatal("Invalid ADMIN_USER_ID")
	}

	backupHour, _ := strconv.Atoi(os.Getenv("BACKUP_HOUR"))
	if backupHour == 0 {
		backupHour = 1 // Default 01.00 WIB
	}

	backupMinute, _ := strconv.Atoi(os.Getenv("BACKUP_MINUTE"))

	timezone := os.Getenv("TIMEZONE")
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}

	return &Config{
		TelegramToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		AdminUserID:   adminID,
		MySQLHost:     os.Getenv("MYSQL_HOST"),
		MySQLPort:     os.Getenv("MYSQL_PORT"),
		MySQLUser:     os.Getenv("MYSQL_USER"),
		MySQLPassword: os.Getenv("MYSQL_PASSWORD"),
		MySQLDatabase: os.Getenv("MYSQL_DATABASE"),
		BackupHour:    backupHour,
		BackupMinute:  backupMinute,
		Timezone:      timezone,
	}
}

// Implement getter methods for handler package
func (c *Config) GetTelegramToken() string { return c.TelegramToken }
func (c *Config) GetAdminUserID() int64    { return c.AdminUserID }
func (c *Config) GetMySQLHost() string     { return c.MySQLHost }
func (c *Config) GetMySQLPort() string     { return c.MySQLPort }
func (c *Config) GetMySQLUser() string     { return c.MySQLUser }
func (c *Config) GetMySQLPassword() string { return c.MySQLPassword }
func (c *Config) GetMySQLDatabase() string { return c.MySQLDatabase }
func (c *Config) GetBackupHour() int       { return c.BackupHour }
func (c *Config) GetBackupMinute() int     { return c.BackupMinute }
func (c *Config) GetTimezone() string      { return c.Timezone }

// CheckDatabaseConnection checks if MySQL database is accessible
func CheckDatabaseConnection(config *Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
		config.MySQLUser,
		config.MySQLPassword,
		config.MySQLHost,
		config.MySQLPort,
		config.MySQLDatabase,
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
