package handler

import (
	"fmt"
)

func (b *Bot) HandleStatus(chatID int64) {
	// Check database connection
	err := b.checkDatabase()

	var dbStatus string
	if err != nil {
		dbStatus = fmt.Sprintf("❌ <b>Database:</b> Error\n<code>%v</code>", err)
	} else {
		dbStatus = "✅ <b>Database:</b> Connected"
	}

	schedule := b.scheduler.GetSchedule()

	status := fmt.Sprintf(
		"📊 <b>Status Bot MySQL Backup</b>\n\n"+
			"🤖 <b>Bot:</b> Online\n"+
			"%s\n\n"+
			"⏰ <b>Jadwal Backup:</b>\n"+
			"Setiap hari jam %s WIB\n\n"+
			"🗄️ <b>Database:</b> %s",
		dbStatus,
		schedule,
		b.config.MySQLDatabase,
	)

	b.sendMessage(chatID, status)
}
