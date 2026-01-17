package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/brandonwhited-dev/twitchkit-eventsub"
	"github.com/brandonwhited-dev/twitchkit-helix"
	"github.com/brandonwhited-dev/twitchkit-irc"
)

func main() {
	// get the values
	oauth := "YOUR_TWITCH_OAUTH"       // must have chat:read perm (do not include OAuth2:)
	clientID := "YOUR_CLIENT_ID"       // Client ID linked with the oauth
	username := "YOUR_TWITCH_USERNAME" // name of the account linked to your OAuth
	channel := "CHANNEL_NAME"          // name of the channel you want to read messages from

	// ===Connect to twitch IRC===
	// Create a message channel
	chatMessages := make(chan twitchkitirc.ChatMessage)

	// Start recieving messages
	err := twitchkitirc.Start(chatMessages, oauth, username, channel)
	if err != nil {
		log.Fatal("IRC Error: ", err)
	}

	// Handle messages
	go func() {
		for message := range chatMessages {
			fmt.Printf("%s: %s \n", message.Username, message.Message)
		}
	}()

	// ===Create Helix API Client===
	helixClient := twitchkithelix.NewClient(&clientID, &oauth, nil)

	// Send a hello message to twitch chat
	sourceOnly := true
	req := twitchkithelix.SendMessageRequest{
		BroadcasterID: "BroadcasterID",
		SenderID:      "SenderID",
		Message:       "Hello, Twitch!",
		ForSourceOnly: &sourceOnly,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = helixClient.SendMessage(ctx, req)
	if err != nil {
		log.Println("Send Message Erorr: ", err)
	}

	// ===Startup Event Sub===
	// Make a channel to recieve events
	eventSubChan := make(chan twitchkiteventsub.Event)
	// Open a connection to Event Sub
	eventSubWebsocket := twitchkiteventsub.NewEventSubWebsocket(eventSubChan)
	go func() {
		eventSubWebsocket.Connect()
	}()
	// Handle events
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
						BroadcasterUserID: channel,
					},
				)
				if err != nil {
					log.Fatal("SUBSCRIPTION INIT ERROR: ", err)
				}
			}
		case "notification":
			// Handle events
			log.Println(event)
		}
	}
}
