package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/brandonwhited-dev/twitchkit-eventsub"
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

	// Send a hello message to twitch chat
	req := twitchkithelix.SendMessageRequest{
		BroadcasterID: channelID,
		SenderID:      channelID,
		Message:       "Hello, Twitch!",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = helixClient.SendMessage(ctx, req)
	if err != nil {
		log.Println("Send Message Erorr: ", err)
	}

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
			if message.Message == "!test" {
				req := twitchkithelix.SendMessageRequest{
					BroadcasterID: channelID,
					SenderID:      channelID,
					Message:       "The test command worked!",
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				_, err = helixClient.SendMessage(ctx, req)
				if err != nil {
					log.Println("Send Message Erorr: ", err)
				}
			}
		}
	}()

	// ===Startup Event Sub===
	// Make a channel to recieve events
	eventSubChan := make(chan twitchkiteventsub.Event)

	// Open a connection to Event Sub
	eventSubWebsocket := twitchkiteventsub.NewEventSubWebsocket(eventSubChan)
	go func() {
		eventSubWebsocket.Connect()
	}()

	// Handle events
	go func() {
		firstWelcome := true // Guarding against multiple session welcomes
		for event := range eventSubChan {
			switch event.MessageType {
			case "session_welcome":
				//initialze subscriptions
				if firstWelcome {
					firstWelcome = false
					ctx := context.Background()
					ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()

					_, err := helixClient.EventStreamOnline(
						ctx,
						eventSubWebsocket.Session.ID,
						twitchkithelix.ConditionStreamOnline{
							BroadcasterUserID: channelID,
						},
					)
					if err != nil {
						log.Fatal("SUBSCRIPTION INIT ERROR: ", err)
					}
				}
			case "notification":
				// Handle events
				log.Println(event)

				req := twitchkithelix.SendMessageRequest{
					BroadcasterID: channelID,
					SenderID:      channelID,
					Message:       "Stream Online!",
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				_, err = helixClient.SendMessage(ctx, req)
				if err != nil {
					log.Println("Send Message Erorr: ", err)
				}
			}
		}
	}()

	select {}
}
