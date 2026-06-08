package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"smart-reminder/internal/importer"
	"smart-reminder/internal/models"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	DB  *sql.DB
	Tpl *template.Template
}

func NewHandler(db *sql.DB, tpl *template.Template) *Handler {
	return &Handler{DB: db, Tpl: tpl}
}

// RegisterRoutes регистрирует все маршруты
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/debug", h.DebugReminders)
	r.Get("/", h.ListReminders)
	r.Get("/new", h.NewReminderForm)
	r.Post("/new", h.CreateReminder)
	r.Get("/edit/{id}", h.EditReminderForm)
	r.Post("/edit/{id}", h.UpdateReminder)
	r.Post("/delete/{id}", h.DeleteReminder)
	r.Get("/upload", h.UploadForm)
	r.Post("/upload", h.HandleUpload)
	r.Get("/done/{id}", h.MarkDone) // можно через POST, но для простоты GET
}

// ListReminders - главная страница со списком
func (h *Handler) ListReminders(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("status")
	if filter == "" {
		filter = "pending"
	}
	reminders, err := models.ListReminders(h.DB, filter)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	data := struct {
		Reminders []models.Reminder
		Filter    string
	}{
		Reminders: reminders,
		Filter:    filter,
	}
	h.Tpl.ExecuteTemplate(w, "list.html", data)
}

// NewReminderForm - форма создания
func (h *Handler) NewReminderForm(w http.ResponseWriter, r *http.Request) {
	h.Tpl.ExecuteTemplate(w, "form.html", nil)
}

// CreateReminder - обработка создания
func (h *Handler) CreateReminder(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	dueDateStr := r.FormValue("due_date")
	dueDate, err := time.Parse("2006-01-02T15:04", dueDateStr) // тип datetime-local
	if err != nil {
		http.Error(w, "неверный формат даты", 400)
		return
	}
	reminder := &models.Reminder{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		DueDate:     dueDate,
		Priority:    r.FormValue("priority"),
		RepeatRule:  sql.NullString{String: r.FormValue("repeat_rule"), Valid: r.FormValue("repeat_rule") != ""},
	}
	if _, err := models.CreateReminder(h.DB, reminder); err != nil {
		http.Error(w, "ошибка сохранения", 500)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// EditReminderForm - форма редактирования
func (h *Handler) EditReminderForm(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	rem, err := models.GetReminder(h.DB, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h.Tpl.ExecuteTemplate(w, "form.html", rem)
}

// UpdateReminder - обновление
func (h *Handler) UpdateReminder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idStr)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	dueDate, _ := time.Parse("2006-01-02T15:04", r.FormValue("due_date"))
	rem := &models.Reminder{
		ID:          id,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		DueDate:     dueDate,
		Priority:    r.FormValue("priority"),
		RepeatRule:  sql.NullString{String: r.FormValue("repeat_rule"), Valid: r.FormValue("repeat_rule") != ""},
	}
	if err := models.UpdateReminder(h.DB, rem); err != nil {
		http.Error(w, "ошибка обновления", 500)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// DeleteReminder - удаление
func (h *Handler) DeleteReminder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idStr)
	models.DeleteReminder(h.DB, id)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// MarkDone - пометить выполненным
func (h *Handler) MarkDone(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idStr)
	models.MarkReminderDone(h.DB, id)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// UploadForm - страница импорта
func (h *Handler) UploadForm(w http.ResponseWriter, r *http.Request) {
	h.Tpl.ExecuteTemplate(w, "upload.html", nil)
}

// HandleUpload - обрабатывает загрузку Excel
func (h *Handler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("excelfile")
	if err != nil {
		http.Error(w, "файл не найден", 400)
		return
	}
	defer file.Close()

	// Проверяем расширение
	if header.Filename[len(header.Filename)-5:] != ".xlsx" {
		http.Error(w, "разрешены только .xlsx файлы", 400)
		return
	}

	// Сохраняем во временный файл
	tmpFile, err := os.CreateTemp("", "upload-*.xlsx")
	if err != nil {
		http.Error(w, "ошибка сервера", 500)
		return
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.ReadFrom(file); err != nil {
		http.Error(w, "не удалось сохранить", 500)
		return
	}

	// Парсим
	inputs, err := importer.ParseRemindersFromExcel(tmpFile.Name())
	if err != nil {
		http.Error(w, "ошибка парсинга Excel: "+err.Error(), 400)
		return
	}

	count := 0
	for _, in := range inputs {
		r := models.Reminder{
			Title:       in.Title,
			Description: in.Description,
			DueDate:     in.DueDate,
			Priority:    in.Priority,
			RepeatRule:  sql.NullString{String: in.RepeatRule, Valid: in.RepeatRule != ""},
		}
		if _, err := models.CreateReminder(h.DB, &r); err != nil {
			log.Printf("error inserting reminder: %v", err)
			continue
		}
		count++
	}

	// Показываем результат
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.Redirect(w, r, "/?imported="+strconv.Itoa(count), http.StatusSeeOther)
}

func (h *Handler) DebugReminders(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	reminders, err := models.GetDueReminders(h.DB, now)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "Текущее время: %s\n", now.Format("02.01.2006 15:04:05"))
	for _, rem := range reminders {
		fmt.Fprintf(w, "ID: %d, Title: %s, Due: %s, Status: %s\n",
			rem.ID, rem.Title, rem.DueDate.Format("02.01.2006 15:04"), rem.Status)
	}
}
