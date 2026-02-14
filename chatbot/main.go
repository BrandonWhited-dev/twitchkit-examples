package main

import (
	"fmt"
	"log"
	"os"

	messagehandler "github.com/brandonwhited-dev/internal/message_handler"
	"github.com/brandonwhited-dev/twitchkit-helix"
	"github.com/brandonwhited-dev/twitchkit-irc"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println("No .env file")
	}
	// get the values
	userAccessToken := os.Getenv("TWITCHKIT_USER_ACCESS_TOKEN") // app access token created with twitch-cli, Required Scopes: user:write:chat user:bot
	clientID := os.Getenv("TWITCHKIT_CLIENT_ID")                // client id that is related to the App Access Token
	channelID := os.Getenv("TWITCHKIT_CHANNEL_ID")              // Id of the bots channel
	username := os.Getenv("TWITCHKIT_USERNAME")                 // name of the account linked to your OAuth
	channel := os.Getenv("TWITCHKIT_CHANNEL")                   // name of the channel you want to read messages from

	// ===Create Helix API Client===
	helixClient := twitchkithelix.NewClient(&clientID, &userAccessToken, nil)
	mh := messagehandler.INIT(helixClient, channelID, channel)

	// create new message handler

	// ===Connect to twitch IRC===
	// Create a message channel
	chatMessages := make(chan twitchkitirc.ChatMessage)

	// Start recieving messages
	go func() {
		err = twitchkitirc.Start(chatMessages, userAccessToken, username, channel)
		if err != nil {
			log.Fatal("IRC Error: ", err)
		}
	}()

	// Handle messages
	go func() {
		for message := range chatMessages {
			fmt.Printf("%s: %s \n", message.Username, message.Message)
			mh.HandleMessage(message)
		}
	}()

	for {
	}
}
