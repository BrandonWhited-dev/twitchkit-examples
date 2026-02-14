package messagehandler

import (
	"context"
	"github.com/brandonwhited-dev/twitchkit-helix"
	"time"
)

func sendMessage(helixClient twitchkithelix.Client, channelID, message string) error {
	// Send a hello message to twitch chat
	req := twitchkithelix.SendMessageRequest{
		BroadcasterID: channelID,
		SenderID:      channelID,
		Message:       message,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := helixClient.SendMessage(ctx, req)
	if err != nil {
		return err
	}
	return nil
}
