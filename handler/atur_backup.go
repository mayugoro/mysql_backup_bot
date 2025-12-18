package handler

import (
	"fmt"
	"strconv"
)

func (b *Bot) HandleAturBackup(chatID int64, args []string) {
	if len(args) != 2 {
		b.sendMessage(chatID,
			"❌ Format salah!\n\n"+
				"Gunakan: /aturbackup <menit> <jam>\n"+
				"Contoh: /aturbackup 30 02\n"+
				"(backup jam 02:30 WIB)")
		return
	}

	minute, err1 := strconv.Atoi(args[0])
	hour, err2 := strconv.Atoi(args[1])

	if err1 != nil || err2 != nil || minute < 0 || minute > 59 || hour < 0 || hour > 23 {
		b.sendMessage(chatID,
			"❌ Nilai tidak valid!\n\n"+
				"Menit: 0-59\n"+
				"Jam: 0-23")
		return
	}

	// Update schedule
	if err := b.scheduler.UpdateSchedule(hour, minute); err != nil {
		b.sendMessage(chatID, fmt.Sprintf("❌ Gagal mengatur jadwal: %v", err))
		return
	}

	msg := fmt.Sprintf(
		"✅ <b>Jadwal backup berhasil diubah!</b>\n\n"+
			"⏰ Backup otomatis setiap hari pada:\n"+
			"🕐 <b>%02d:%02d WIB</b>",
		hour, minute,
	)
	b.sendMessage(chatID, msg)
}
