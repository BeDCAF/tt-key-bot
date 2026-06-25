package bot

import (
	"fmt"
	"os/exec"
	"strconv"

	config "github.com/BeDCAF/tt-key-bot/proxy"
	storage "github.com/BeDCAF/tt-key-bot/storage"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type tunnelRat_Bot struct {
	bot    *tgbotapi.BotAPI
	store  *storage.TomlStore
	config config.EndpointConfig
}

func (bot *tunnelRat_Bot) HandleGetKey(chatID int64, userID int64) {
	password, err := bot.store.AddClient(strconv.FormatInt(userID, 10))
	if err != nil {
		bot.sendText(chatID, "Вам уже выдан ключ\n")
	} else {
		cfg := bot.config
		cfg.Username = strconv.FormatInt(userID, 10)
		cfg.Password = password
		link, err := config.NewDeepLink(&cfg)
		if err != nil {
			bot.sendText(chatID, "Ошибка при генерации ключа!")
		} else {
			bot.sendText(chatID, "Ваш ключ и интсрукция:\n")
			bot.sendText(chatID, link)
			bot.sendPDF(chatID, "assets/guide.pdf")
			cmd := exec.Command("systemctl", "restart", "trusttunnel")
			cmd.Run()
		}
	}
}

func (bot *tunnelRat_Bot) sendText(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	bot.bot.Send(msg)
}

func (bot *tunnelRat_Bot) sendPDF(chatID int64, path string) {
	doc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath(path))
	bot.bot.Send(doc)
}

// Конструктор бота
func NewTunnelRatBot(botToken string, storePath string, baseConfig config.EndpointConfig) (*tunnelRat_Bot, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, fmt.Errorf("failed to init bot: %w", err)
	}
	bot.Debug = false

	store := storage.NewTomlStore(storePath)

	trBot := &tunnelRat_Bot{
		bot:    bot,
		store:  store,
		config: baseConfig,
	}

	return trBot, nil
}

func (bot *tunnelRat_Bot) Start() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		text := update.Message.Text

		switch text {
		case "/start":
			bot.sendText(chatID, "Привет! Я выдаю ключи для TrustTunnel.\n Используй /get_key, чтобы получить свой ключ и инструкцию.\n ВАЖНО: ключ выдается только ОДИН раз!")
		case "/get_key":
			userID := update.Message.From.ID
			bot.HandleGetKey(chatID, userID)
		default:
			bot.sendText(chatID, "Неизвестная команда. Используй /get_key, чтобы получить свой ключ и инструкцию.")
		}
	}
	return nil
}
