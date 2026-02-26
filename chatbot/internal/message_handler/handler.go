package messagehandler

import (
	"errors"
	"fmt"
	"strings"

	twitchkithelix "github.com/brandonwhited-dev/twitchkit-helix"
	twitchkitirc "github.com/brandonwhited-dev/twitchkit-irc"
)

type MessageHandler struct {
	helixClient        *twitchkithelix.Client
	channelID          string
	channelName        string
	clientSecret       string
	clientRefreshToken string
}

type Command struct {
	Enabled bool
	Exec    func(*MessageHandler, twitchkitirc.ChatMessage) error
}

var Commands map[string]Command

// Returns a pointer to a new message handler struct
func INIT(helixClient *twitchkithelix.Client, channelID, channelName, clientSecret, clientRefreshToken string) *MessageHandler {
	mh := &MessageHandler{
		helixClient:        helixClient,
		channelID:          channelID,
		channelName:        channelName,
		clientSecret:       clientSecret,
		clientRefreshToken: clientRefreshToken,
	}

	Commands = map[string]Command{
		"!lurk": {
			Enabled: true,
			Exec: func(mh *MessageHandler, message twitchkitirc.ChatMessage) error {
				err := sendMessage(*mh.helixClient, mh.channelID, fmt.Sprintf("Thank you for the lurk %s", message.Username))
				if err != nil {
					return err
				}
				return nil
			},
		},
		"!disabled": {
			Enabled: false,
			Exec: func(mh *MessageHandler, message twitchkitirc.ChatMessage) error {
				err := sendMessage(*mh.helixClient, mh.channelID, "This is supposed to be disabled, You should not be seeing this message")
				if err != nil {
					return err
				}
				return nil
			},
		},
	}

	return mh
}

func (mh *MessageHandler) HandleMessage(message twitchkitirc.ChatMessage) {
	parsedMessage := strings.Split(message.Message, " ")
	if !strings.HasPrefix(parsedMessage[0], "!") {
		return
	}

	cmd, ok := Commands[parsedMessage[0]]
	if !ok {
		return
	}
	if !cmd.Enabled {
		return
	}
	retries := 2
	for range retries {
		err := cmd.Exec(mh, message)
		if err != nil {
			// TODO: handle error
			fmt.Println("ERROR: ", err)
			// TODO: add refresher to the twitchkit helix lib
			if errors.Is(twitchkithelix.AuthErr, err) {
				_, err := mh.helixClient.Refresh(mh.clientSecret, mh.clientRefreshToken)
				if err != nil {
					fmt.Println("Refresh Token ERROR: ", err)
					return
				}
			}
			continue
		}
		break
	}
}
