# MySQL Backup Bot

Bot Telegram untuk backup database MySQL secara otomatis dengan kompresi gzip.

## ✨ Fitur

- 🔄 Backup database MySQL otomatis sesuai jadwal
- 📦 Kompresi gzip (ukuran file 10x lebih kecil)
- 📤 Kirim file backup langsung ke Telegram
- 🗑️ File tidak tersimpan di server (langsung dihapus setelah dikirim)
- 🔒 Akses terbatas hanya untuk admin
- ⏰ Jadwal backup yang bisa diatur ulang
- 📊 Monitor status database dan bot

## 📋 Perintah Bot

| Perintah | Deskripsi |
|----------|-----------|
| `/status` | Lihat status bot dan koneksi database |
| `/backupsekarang` | Backup database secara manual |
| `/cekjadwal` | Lihat jadwal backup yang sedang aktif |
| `/aturbackup <menit> <jam>` | Ubah jadwal backup otomatis |
| `/help` | Tampilkan bantuan |

### Contoh Penggunaan

```
/aturbackup 30 02
```
Akan mengatur backup otomatis setiap hari jam 02:30 WIB

## 🚀 Instalasi

### 1. Persiapan

Pastikan sudah terinstall:
- Go 1.21 atau lebih baru
- MySQL/MariaDB
- `mysqldump` (biasanya sudah terinstall bersama MySQL)

### 2. Clone Repository

```bash
git clone <repository-url>
cd MySQL_BACKUP_BOT
```

### 3. Konfigurasi

Copy file `.env.example` menjadi `.env`:

```bash
copy .env.example .env
```

Edit file `.env` dan isi dengan konfigurasi Anda:

```env
# Telegram Bot Configuration
TELEGRAM_BOT_TOKEN=your_bot_token_from_botfather
ADMIN_USER_ID=your_telegram_user_id

# MySQL Configuration
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_mysql_password
MYSQL_DATABASE=your_database_name

# Backup Configuration
BACKUP_HOUR=1
BACKUP_MINUTE=0
TIMEZONE=Asia/Jakarta
```

#### Cara Mendapatkan Token & User ID:

1. **Bot Token**: 
   - Chat dengan [@BotFather](https://t.me/botfather) di Telegram
   - Ketik `/newbot` dan ikuti instruksi
   - Copy token yang diberikan

2. **User ID**:
   - Chat dengan [@userinfobot](https://t.me/userinfobot) di Telegram
   - Bot akan memberikan User ID Anda

### 4. Install Dependencies

```bash
go mod download
```

### 5. Build & Run

**Build:**
```bash
go build -o mysql-backup-bot.exe
```

**Run:**
```bash
.\mysql-backup-bot.exe
```

Atau langsung run tanpa build:
```bash
go run .
```

## 📝 Catatan Penting

### File Backup
- Nama file: `database.sql.gz`
- Format: SQL dump terkompresi dengan gzip
- Ukuran: Biasanya 5-10x lebih kecil dari SQL biasa
- **File tidak tersimpan di server**, langsung dihapus setelah dikirim ke Telegram

### Jadwal Backup
- Default: Setiap hari jam 01:00 WIB
- Timezone: Asia/Jakarta (WIB)
- Bisa diubah kapan saja dengan `/aturbackup`

### Keamanan
- Hanya admin (User ID yang terdaftar) yang bisa mengakses bot
- Password MySQL disimpan di file `.env` (jangan di-commit ke git)
- Pastikan file `.env` ada di `.gitignore`

## 🔧 Troubleshooting

### Error: mysqldump not found
**Windows:**
- Tambahkan path MySQL ke Environment Variables
- Biasanya di: `C:\Program Files\MySQL\MySQL Server 8.0\bin`

**Linux:**
```bash
sudo apt-get install mysql-client
```

### Error: Access denied for user
- Periksa username dan password MySQL di file `.env`
- Pastikan user memiliki akses ke database

### Error: Bot tidak merespon
- Periksa TELEGRAM_BOT_TOKEN sudah benar
- Pastikan ADMIN_USER_ID sudah benar
- Cek koneksi internet

## 📂 Struktur Proyek

```
MySQL_BACKUP_BOT/
├── handler/
│   ├── bot.go              # Core bot logic
│   ├── status.go           # Handler /status
│   ├── cek_jadwal.go       # Handler /cekjadwal
│   ├── atur_backup.go      # Handler /aturbackup
│   ├── backup_now.go       # Handler /backupsekarang
│   └── scheduler.go        # Cron scheduler
├── main.go                 # Entry point
├── config.go               # Configuration loader
├── backup.go               # MySQL backup functions
├── scheduler.go            # Main scheduler
├── go.mod                  # Go dependencies
├── .env                    # Configuration (jangan di-commit!)
├── .env.example            # Template konfigurasi
├── .gitignore              # Git ignore rules
└── README.md               # Dokumentasi
```

## 🛠️ Development

Untuk development, jalankan dengan mode debug:

```go
bot.Debug = true  // di handler/bot.go
```

## 📄 License

MIT License

## 🤝 Kontribusi

Pull requests are welcome!

## 📞 Support

Jika ada pertanyaan atau masalah, silakan buat issue di repository ini.

---

**Dibuat dengan ❤️ menggunakan Go dan Telegram Bot API**
