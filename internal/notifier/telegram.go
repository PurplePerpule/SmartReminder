package notifier

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

type TelegramNotifier struct {
	BotToken string
	ChatID   string
	client   *http.Client
}

func NewTelegramNotifier(botToken, chatID string) *TelegramNotifier {
	// Создаём HTTP-клиент с таймаутом и поддержкой прокси
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Прокси можно задать через переменные окружения:
	// HTTP_PROXY или HTTPS_PROXY (например, http://proxy:3128)
	// или socks5://user:pass@proxy:1080
	proxyURL := os.Getenv("TELEGRAM_PROXY") // можно отдельную переменную
	if proxyURL == "" {
		proxyURL = os.Getenv("HTTPS_PROXY")
	}
	if proxyURL == "" {
		proxyURL = os.Getenv("HTTP_PROXY")
	}
	if proxyURL != "" {
		proxy, err := url.Parse(proxyURL)
		if err == nil {
			transport := &http.Transport{
				Proxy: http.ProxyURL(proxy),
			}
			client.Transport = transport
		}
	}

	return &TelegramNotifier{
		BotToken: botToken,
		ChatID:   chatID,
		client:   client,
	}
}

func (t *TelegramNotifier) Send(title, message string) error {
	text := fmt.Sprintf("*%s*\n%s", title, message)
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.BotToken)

	resp, err := t.client.PostForm(apiURL, url.Values{
		"chat_id":    {t.ChatID},
		"text":       {text},
		"parse_mode": {"Markdown"},
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("telegram API returned status %d", resp.StatusCode)
	}
	return nil
}
