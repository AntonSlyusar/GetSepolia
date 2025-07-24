package main

import (
	"GETSEPOLIA/internal/ethlist"
	"GETSEPOLIA/internal/session"
	"log"
)

func main() {
	walletsAndProxy, err := ethlist.ParseEthList("ethList.txt")
	if err != nil {
		log.Fatalf("Помилка парсингу:%v", err)
	}

	for _, addr := range walletsAndProxy {
		err := session.StartSession(addr.Address, addr.Proxy)
		if err != nil {
			log.Fatalf("Помилка під час сесії:%v", err)
		}
	}

}
