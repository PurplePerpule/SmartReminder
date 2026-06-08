package scheduler

import (
	"database/sql"
	"log"
	"smart-reminder/internal/models"
	"smart-reminder/internal/notifier"
	"time"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	db       *sql.DB
	cron     *cron.Cron
	notifier notifier.Notifier
}

func NewScheduler(db *sql.DB, n notifier.Notifier) *Scheduler {
	return &Scheduler{
		db:       db,
		cron:     cron.New(),
		notifier: n,
	}
}

func (s *Scheduler) Start() {
	s.cron.AddFunc("* * * * *", s.checkReminders)
	s.cron.Start()
	log.Println("Планировщик запущен")
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
}

func (s *Scheduler) checkReminders() {
	log.Println("SCHEDULER: проверка началась")
	if s.notifier == nil {
		log.Println("SCHEDULER: notifier is nil – выход")
		return
	}
	now := time.Now()
	reminders, err := models.GetDueReminders(s.db, now)
	if err != nil {
		log.Printf("SCHEDULER: ошибка получения напоминаний: %v", err)
		return
	}
	log.Printf("SCHEDULER: найдено %d напоминаний", len(reminders))
	for _, rem := range reminders {
		log.Printf("SCHEDULER: обрабатываю ID=%d, Title=%s", rem.ID, rem.Title)
		// Временно убираем проверку notified_at
		// if rem.NotifiedAt.Valid && rem.NotifiedAt.Time.Truncate(24*time.Hour).Equal(now.Truncate(24*time.Hour)) {
		//     log.Printf("SCHEDULER: уже уведомляли сегодня ID=%d", rem.ID)
		//     continue
		// }
		title := "Напоминание: " + rem.Title
		message := rem.Description
		if message == "" {
			message = "Срок: " + rem.DueDate.Format("02.01.2006 15:04")
		}
		log.Printf("SCHEDULER: отправляю уведомление для ID=%d", rem.ID)
		if err := s.notifier.Send(title, message); err != nil {
			log.Printf("SCHEDULER: ошибка отправки ID=%d: %v", rem.ID, err)
		} else {
			log.Printf("SCHEDULER: успешно отправлено ID=%d", rem.ID)
		}
		// Обновим notified_at, даже если была ошибка? Пока пропустим.
	}
}
