package handler

import (
	"fmt"
)

func (b *Bot) HandleCekJadwal(chatID int64) {
	schedule := b.scheduler.GetSchedule()
	msg := fmt.Sprintf(
		"⏰ <b>Jadwal Backup Saat Ini</b>\n\n"+
			"Backup otomatis setiap hari pada:\n"+
			"🕐 <b>%s WIB</b>\n\n"+
			"Gunakan /aturbackup untuk mengubah jadwal",
		schedule,
	)
	b.sendMessage(chatID, msg)
}
