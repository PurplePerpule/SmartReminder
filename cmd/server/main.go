package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"smart-reminder/internal/handlers"
	"smart-reminder/internal/models"
	"smart-reminder/internal/notifier"
	"smart-reminder/internal/scheduler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	// Загружаем .env файл (если есть)
	godotenv.Load()

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "reminders.db"
	}

	db, err := models.InitDB(dbPath)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}
	defer db.Close()

	// Парсим шаблоны с базовым
	tpl := template.Must(template.New("base").ParseGlob("web/templates/*.html"))

	// Создаём обработчики
	h := handlers.NewHandler(db, tpl)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Статические файлы
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	h.RegisterRoutes(r)

	// Настройка уведомлений
	var notifierInstance notifier.Notifier

	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	telegramChatID := os.Getenv("TELEGRAM_CHAT_ID")
	if telegramToken != "" && telegramChatID != "" {
		notifierInstance = notifier.NewTelegramNotifier(telegramToken, telegramChatID)
	} else {
		log.Println("Telegram credentials not set – уведомления отключены")
		// можно сделать заглушку-пустышку или просто не запускать планировщик
		// пока оставим nil, но в scheduler проверку на nil нужно добавить
	}

	// Запускаем планировщик только если есть notifierInstance
	if notifierInstance != nil {
		sched := scheduler.NewScheduler(db, notifierInstance)
		sched.Start()
		defer sched.Stop()
	}

	// Старт HTTP-сервера
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
