# Overview
[Chatbot](https://github.com/BrandonWhited-dev/twitchkit-examples/tree/main/chatbot) is a basic chatbot that connect to twitch irc to read messages, and then processes those messages. If a command is triggered it will respond accordingly. Try typing "!lurk" at https://twitch.tv/twitchkit_dev/chat (This is hosted on my home server.)

# Installation
```bash
git clone https://github.com/BrandonWhited-dev/twitchkit-examples
cd twitchkit-examples/chatbot
```
Add Env Variables
> - TWITCHKIT_USER_ACCESS_TOKEN     (Required Scopes: user:write:chat user:read:chat chat:read)
> - TWITCHKIT_CLIENT_ID     (id related to the App Access Token)
> - TWITCHKIT_REFRESH_TOKEN     (token that refreshes the app access token)
> - TWITCHKIT_CLIENT_SECRET     (secret linked to the client id)
> - TWITCHKIT_CHANNEL_ID        (id of the bots channel)
> - TWITCHKIT_USERNAME      (name of the account linked to the client id)
> - TWITCHKIT_CHANNEL       (name of the channel you want to read messages from)

