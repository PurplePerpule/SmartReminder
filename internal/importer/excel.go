package importer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type ReminderInput struct {
	Title       string
	Description string
	DueDate     time.Time
	Priority    string
	RepeatRule  string
}

// ParseRemindersFromExcel читает .xlsx файл и возвращает список напоминаний.
// Ожидает столбцы: A - Title, B - Description, C - DueDate (гибкий формат), D - Priority, E - RepeatRule
func ParseRemindersFromExcel(filePath string) ([]ReminderInput, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("open excel: %w", err)
	}
	defer f.Close()

	// Берём первый лист
	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("get rows: %w", err)
	}

	var reminders []ReminderInput
	for i, row := range rows {
		// Пропускаем полностью пустые строки
		if len(row) == 0 || (len(row) == 1 && row[0] == "") {
			continue
		}
		// Первая строка — заголовки (пропускаем)
		if i == 0 {
			// Можно прочитать заголовки и автоматически определить столбцы, но пока пропускаем
			continue
		}

		// Безопасно извлекаем значения
		getCell := func(colIdx int) string {
			if colIdx < len(row) {
				return strings.TrimSpace(row[colIdx])
			}
			return ""
		}

		title := getCell(0)
		description := getCell(1)
		dateStr := getCell(2)
		priority := getCell(3)
		repeatRule := getCell(4)

		if title == "" || dateStr == "" {
			continue // обязательные поля
		}

		// Нормализуем приоритет
		if priority == "" {
			priority = "normal"
		}
		priority = strings.ToLower(priority)
		if priority != "low" && priority != "normal" && priority != "high" {
			priority = "normal"
		}

		// Парсим дату с поддержкой человеческих выражений
		dueDate, err := parseDate(dateStr)
		if err != nil {
			// логируем ошибку, но строку пропускаем, чтобы не валить весь импорт
			fmt.Printf("skipping row %d: failed to parse date '%s': %v\n", i+1, dateStr, err)
			continue
		}

		reminders = append(reminders, ReminderInput{
			Title:       title,
			Description: description,
			DueDate:     dueDate,
			Priority:    priority,
			RepeatRule:  repeatRule,
		})
	}
	return reminders, nil
}

// parseDate разбирает строку даты: стандартные форматы + "сегодня", "завтра", "через X дней/недель/месяцев"
func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	now := time.Now()

	// 1. Человеческие выражения
	switch strings.ToLower(s) {
	case "сегодня", "today":
		return time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location()), nil
	case "завтра", "tomorrow":
		tomorrow := now.AddDate(0, 0, 1)
		return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 9, 0, 0, 0, now.Location()), nil
	}

	// 2. "через N дней/недель/месяцев"
	reRelative := regexp.MustCompile(`(?i)через\s+(\d+)\s*(дня|дней|день|неделю|недели|недель|месяц|месяца|месяцев)`)
	matches := reRelative.FindStringSubmatch(s)
	if len(matches) == 3 {
		num, err := strconv.Atoi(matches[1])
		if err == nil {
			unit := strings.ToLower(matches[2])
			var target time.Time
			switch {
			case strings.HasPrefix(unit, "д"):
				target = now.AddDate(0, 0, num)
			case strings.HasPrefix(unit, "нед"):
				target = now.AddDate(0, 0, num*7)
			case strings.HasPrefix(unit, "мес"):
				target = now.AddDate(0, num, 0)
			}
			return time.Date(target.Year(), target.Month(), target.Day(), 9, 0, 0, 0, now.Location()), nil
		}
	}

	// 3. Стандартные форматы
	formats := []string{
		"02.01.2006 15:04",
		"02.01.2006",
		"2006-01-02 15:04",
		"2006-01-02",
		"02/01/2006 15:04",
		"02/01/2006",
	}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, s, now.Location()); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("не удалось распознать дату: %s", s)
}
