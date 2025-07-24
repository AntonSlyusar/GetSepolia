package ethlist

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type WalletAndProxy struct{
	Address string
	Proxy string
}

func ParseEthList(listname string) ([]WalletAndProxy, error) {
	var walletProxyList []WalletAndProxy

	file, err := os.Open(listname)
	if err != nil {
		fmt.Println("помилка при зчитуванні файлу:", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan(){
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line,"#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) > 2 {
			return nil, fmt.Errorf("некоректний формат у рядку %d: %q", lineNum, line)
		}
		entry := WalletAndProxy{
			Address: parts[0],
			Proxy: "",
		}
		if len(parts) == 2 {
			entry.Proxy = parts[1]
		}
		walletProxyList = append(walletProxyList, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("помилка зчитування: %w", err)
	}
	return walletProxyList, err
}
