package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/joho/godotenv"
)

type User struct {
	Language string
	Gender   string
	Height   int
	Weight   int
	Age      int
	Goal     string
	Activity string
	Calories int
	Protein  int
	Fat      int
	Carbs    int
}

var users = make(map[int64]*User)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Ошибка: .env файл не найден")
	}

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("Токен не найден в переменной BOT_TOKEN")
	}

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true
	log.Printf("Авторизация под аккаунтом %s - main.go:47", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, _ := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		msgText := update.Message.Text

		user, exists := users[chatID]
		if !exists {
			users[chatID] = &User{}
			user = users[chatID]
		}

		if msgText == "/start" {
			msg := tgbotapi.NewMessage(chatID, "Привет! 👋 На каком языке вы хотите получать рекомендации? (русский/english)")
			bot.Send(msg)
			continue
		}

		if user.Language == "" {
			if strings.ToLower(msgText) == "русский" || strings.ToLower(msgText) == "russian" {
				user.Language = "ru"
			} else if strings.ToLower(msgText) == "english" || strings.ToLower(msgText) == "английский" {
				user.Language = "en"
			} else {
				bot.Send(tgbotapi.NewMessage(chatID, "Пожалуйста, выберите: русский или english"))
				continue
			}
			bot.Send(tgbotapi.NewMessage(chatID, "Введите данные в формате: пол рост вес возраст цель (похудение/поддержание/набор) активность (низкая/средняя/высокая)\nПример: женский 165 60 25 похудение средняя"))
			continue
		}

		if user.Gender == "" {
			parts := strings.Split(msgText, " ")
			if len(parts) != 6 {
				bot.Send(tgbotapi.NewMessage(chatID, "Неверный формат. Введите: пол рост вес возраст цель активность"))
				continue
			}
			user.Gender = parts[0]
			user.Height, _ = strconv.Atoi(parts[1])
			user.Weight, _ = strconv.Atoi(parts[2])
			user.Age, _ = strconv.Atoi(parts[3])
			user.Goal = parts[4]
			user.Activity = parts[5]

			user.Calories = calculateCalories(user)
			user.Protein, user.Fat, user.Carbs = calculateMacros(user)

			response := fmt.Sprintf("📊 Ваша норма калорий: %d ккал\nБелки: %d г | Жиры: %d г | Углеводы: %d г",
				user.Calories, user.Protein, user.Fat, user.Carbs)
			bot.Send(tgbotapi.NewMessage(chatID, response))
			bot.Send(tgbotapi.NewMessage(chatID, "Теперь вы можете отслеживать вес, получать советы и уведомления. Напишите \"вес 58\" для обновления текущего веса."))
			continue
		}

		if strings.HasPrefix(msgText, "вес ") {
			weightStr := strings.TrimPrefix(msgText, "вес ")
			weight, err := strconv.Atoi(weightStr)
			if err == nil {
				user.Weight = weight
				bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Вес обновлён: %d кг", weight)))
			} else {
				bot.Send(tgbotapi.NewMessage(chatID, "Неверный формат. Пример: вес 58"))
			}
			continue
		}

		bot.Send(tgbotapi.NewMessage(chatID, "Я вас не понял. Введите команду или /start для начала."))
	}
}

func calculateCalories(u *User) int {
	var bmr float64
	if strings.ToLower(u.Gender) == "мужской" {
		bmr = 10*float64(u.Weight) + 6.25*float64(u.Height) - 5*float64(u.Age) + 5
	} else {
		bmr = 10*float64(u.Weight) + 6.25*float64(u.Height) - 5*float64(u.Age) - 161
	}

	multiplier := 1.2 // низкая
	if strings.ToLower(u.Activity) == "средняя" {
		multiplier = 1.5
	} else if strings.ToLower(u.Activity) == "высокая" {
		multiplier = 1.8
	}

	calories := int(bmr * multiplier)
	switch strings.ToLower(u.Goal) {
	case "похудение":
		calories -= 300
	case "набор":
		calories += 300
	}
	return calories
}

func calculateMacros(u *User) (protein, fat, carbs int) {
	protein = u.Weight * 2
	fat = u.Weight * 1
	proteinCals := protein * 4
	fatCals := fat * 9
	carbsCals := u.Calories - proteinCals - fatCals
	carbs = carbsCals / 4
	return
}

