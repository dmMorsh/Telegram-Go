package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type UserState struct {
	WaitingReminder bool
}

var userStates = make(map[int64]*UserState)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN not set")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			chatID := update.Message.Chat.ID

			// Проверка, ждем ли напоминание
			if state, ok := userStates[chatID]; ok && state.WaitingReminder {
				handleReminderInput(bot, chatID, update.Message.Text)
				state.WaitingReminder = false
				continue
			}

			if update.Message.IsCommand() {
				switch update.Message.Command() {
				case "start":
					sendMainMenu(bot, chatID)
				default:
					bot.Send(tgbotapi.NewMessage(chatID, "Неизвестная команда 🤔"))
				}
			}
		}

		if update.CallbackQuery != nil {
			data := update.CallbackQuery.Data
			chatID := update.CallbackQuery.Message.Chat.ID

			switch data {
			case "games":
				sendGamesMenu(bot, chatID)
			case "tools":
				sendToolsMenu(bot, chatID)
			case "back":
				sendMainMenu(bot, chatID)
			case "dice":
				msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("🎲 Выпало число: %d", rand.Intn(6)+1))
				bot.Send(msg)
			case "joke":
				msg := tgbotapi.NewMessage(chatID, randomJoke())
				bot.Send(msg)
			case "reminder":
				startReminder(bot, chatID)
			}
		} else if !update.Message.IsCommand() {
			// Если сообщение не команда и не ожидание напоминания, показать главное меню
			bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Неизвестная команда или сообщение. Пожалуйста, используйте меню ниже."))
			sendMainMenu(bot, update.Message.Chat.ID)
		}
	}
}

func sendMainMenu(bot *tgbotapi.BotAPI, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "Главное меню 👇")
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🎲 Игры", "games"),
			tgbotapi.NewInlineKeyboardButtonData("🧠 Инструменты", "tools"),
		),
	)
	bot.Send(msg)
}

func sendGamesMenu(bot *tgbotapi.BotAPI, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "Игры 🎮")
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🎲 Бросить кубик", "dice"),
			tgbotapi.NewInlineKeyboardButtonData("😂 Шутка", "joke"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⬅️ Назад", "back"),
		),
	)
	bot.Send(msg)
}

func sendToolsMenu(bot *tgbotapi.BotAPI, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "Инструменты 🧰")
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⏰ Напоминание", "reminder"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⬅️ Назад", "back"),
		),
	)
	bot.Send(msg)
}

func startReminder(bot *tgbotapi.BotAPI, chatID int64) {
	userStates[chatID] = &UserState{WaitingReminder: true}
	msg := tgbotapi.NewMessage(chatID, "Отправь сообщение в формате:\n\n`10m Позвонить маме`\n\n⏰ где 10m — это через сколько времени (s, m, h)",)
	msg.ParseMode = "Markdown"
	bot.Send(msg)
}

func handleReminderInput(bot *tgbotapi.BotAPI, chatID int64, text string) {
	parts := strings.SplitN(text, " ", 2)
	if len(parts) < 2 {
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Неверный формат. Пример: `5m Сделать кофе`"))
		return
	}

	durationStr := parts[0]
	message := parts[1]

	duration, err := parseDuration(durationStr)
	if err != nil {
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка во времени. Пример: `10s`, `5m`, `2h`"))
		return
	}

	bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Напомню через %s", durationStr)))

	go func() {
		time.Sleep(duration)
		bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("🔔 Напоминание: %s", message)))
	}()
}

func parseDuration(s string) (time.Duration, error) {
	unit := s[len(s)-1]
	value, err := strconv.Atoi(s[:len(s)-1])
	if err != nil {
		return 0, err
	}
	switch unit {
	case 's':
		return time.Duration(value) * time.Second, nil
	case 'm':
		return time.Duration(value) * time.Minute, nil
	case 'h':
		return time.Duration(value) * time.Hour, nil
	default:
		return 0, fmt.Errorf("invalid duration")
	}
}

func randomJoke() string {
	jokes := []string{
		"Код писать надо так , словно человек, который будет его поддерживать  — психопат, который знает, где ты живешь.",
		"Не баг, а фича с неожиданным поведением.",
		"Программисты не спорят — они просто форкают реальность.",
		"Почему программисты путают Хэллоуин и Рождество? Потому что Oct 31 == Dec 25.",
		"В программировании нет ошибок, есть только неожиданные функции.",
		"Лучший способ найти ошибку в коде — это написать новый код.",
		"Если бы у меня был доллар за каждую ошибку в моем коде, я бы мог позволить себе нанять кого-то, чтобы исправить их.",
		"Программист — это человек, который решает проблему, которую вы не знали, что у вас есть, способом, который вы не понимаете.",
		"Компьютеры делают то, что вы им говорите, а не то, что вы хотите.",
		"функция — это просто способ упаковать код, чтобы его можно было использовать снова и снова, пока вы не забудете, что он там.",
		"Есть два основных языка программирования: одним – все недовольны, а  другими никто не пользовался.",
		"С программистами есть страшная проблема —  ты не сможешь понять, что он делает, пока не будет совсем  поздно.",
	}
	return jokes[rand.Intn(len(jokes))]
}
