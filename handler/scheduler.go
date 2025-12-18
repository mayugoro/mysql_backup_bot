package handler

import (
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

type schedulerImpl struct {
	cron     *cron.Cron
	entryID  cron.EntryID
	hour     int
	minute   int
	callback func()
}

func newScheduler(hour, minute int, callback func()) Scheduler {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatal("Gagal load timezone:", err)
	}

	c := cron.New(cron.WithLocation(loc))

	return &schedulerImpl{
		cron:     c,
		hour:     hour,
		minute:   minute,
		callback: callback,
	}
}

func (s *schedulerImpl) Start() error {
	schedule := fmt.Sprintf("%d %d * * *", s.minute, s.hour)

	entryID, err := s.cron.AddFunc(schedule, s.callback)
	if err != nil {
		return fmt.Errorf("gagal menambahkan jadwal: %v", err)
	}

	s.entryID = entryID
	s.cron.Start()

	log.Printf("⏰ Scheduler dimulai: Backup setiap hari jam %02d:%02d WIB", s.hour, s.minute)
	return nil
}

func (s *schedulerImpl) UpdateSchedule(hour, minute int) error {
	// Remove old schedule
	s.cron.Remove(s.entryID)

	// Add new schedule
	schedule := fmt.Sprintf("%d %d * * *", minute, hour)
	entryID, err := s.cron.AddFunc(schedule, s.callback)
	if err != nil {
		return fmt.Errorf("gagal mengupdate jadwal: %v", err)
	}

	s.entryID = entryID
	s.hour = hour
	s.minute = minute

	log.Printf("⏰ Jadwal diupdate: Backup setiap hari jam %02d:%02d WIB", hour, minute)
	return nil
}

func (s *schedulerImpl) GetSchedule() string {
	return fmt.Sprintf("%02d:%02d", s.hour, s.minute)
}

func (s *schedulerImpl) Stop() {
	s.cron.Stop()
	log.Println("⏰ Scheduler dihentikan")
}
