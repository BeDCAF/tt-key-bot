package main

import (
	"log"
	"os"
	"strings"

	bot "github.com/BeDCAF/tt-key-bot/bot"
	config "github.com/BeDCAF/tt-key-bot/proxy"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("BOT_TOKEN not set")
	}

	host := os.Getenv("TT_Hostname")
	if host == "" {
		log.Fatal("TT_Hostname not set")
	}

	addrStr := os.Getenv("TT_Addresses")
	if addrStr == "" {
		log.Fatal("TT_Addresses not set")
	}
	addr := strings.Split(addrStr, ",")

	serverName := os.Getenv("TT_ServerName")
	if serverName == "" {
		log.Fatal("TT_ServerName not set")
	}

	credentials_path := os.Getenv("TT_credentials_path")
	if credentials_path == "" {
		log.Fatal("TT_credentials_path not set")
	}

	var baseConfig config.EndpointConfig = config.EndpointConfig{
		Hostname:         host,
		Addresses:        addr,
		UpstreamProtocol: 1,
		HasIPv6:          false,
		SkipVerification: false,
		AntiDPI:          false,
		Name:             serverName,
	}

	Bot, err := bot.NewTunnelRatBot(token, credentials_path, baseConfig)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Бот начал работу")
	Bot.Start()
}
