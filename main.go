package main

import (
	"GETSEPOLIA/internal/ethlist"
	"GETSEPOLIA/internal/session"
	"GETSEPOLIA/logger"
	"fmt"
	"log"
	"log/slog"
)

func main() {
	logger.InitLogger()
	walletsAndProxy, err := ethlist.ParseEthList("ethList.txt")
	if err != nil {
		slog.Error(fmt.Sprintf("Помилка парсингу: %v", err))
		log.Fatalf("Помилка парсингу:%v", err)
	}

	errorCount := 0
	const maxErrors = 3

	for {
		for _, addr := range walletsAndProxy {
			err := session.StartSession(addr.Address, addr.Proxy)
			if err != nil {
				errorCount++
				slog.Error(fmt.Sprintf("Помилка під час сесії для адреси %s: %v (Помилка %d з %d)",
					addr.Address, err, errorCount, maxErrors))

				if errorCount >= maxErrors {
					slog.Error("Досягнуто ліміт помилок. Завершення програми.")
				}
				continue
			}
		}
		slog.Error("Цикл завершено успішно. Починаємо новий...")
	}
}
