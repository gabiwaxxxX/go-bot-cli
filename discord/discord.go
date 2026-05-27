package discord

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/gabiwaxxxX/bot-cli/dip_tracking"
	"github.com/joho/godotenv"
)

func MyBotDiscord() {
	// Create a new Discord session using the bot token
	godotenv.Load(".env")
	// fmt.Println(os.Getenv("DISCORD_BOT_TOKEN"))
	dg, err := discordgo.New("Bot " + os.Getenv("DISCORD_BOT_TOKEN"))
	if err != nil {
		fmt.Println("Error creating Discord session: ", err)
		return
	}

	// Register messageCreate as a callback for the messageCreate events.
	// dg.AddHandler(messageCreate)
	// dg.AddHandler(dip_tracking.DipTracking)
	notifier := &dip_tracking.DiscordNotifier{Session: dg}
	go dip_tracking.DipTracking(notifier.Notify)

	// In this example, we only care about receiving message events.
	dg.Identify.Intents = discordgo.IntentsGuildMessages

	// Open a websocket connection to Discord and begin listening.
	err = dg.Open()
	if err != nil {
		fmt.Println("error opening connection,", err)
		return
	}

	// Wait here until CTRL-C or other term signal is received.
	fmt.Println("Bot is now running.  Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	// Cleanly close down the Discord session.
	dg.Close()
}

// This function will be called (due to AddHandler above) every time a new
// message is created on any channel that the autenticated bot has access to.
func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {

	// Ignore all messages created by the bot itself
	// This isn't required in this specific example but it's a good practice.
	fmt.Println(m.ChannelID)
	if m.Content == "" {
		s.ChannelMessageSend(m.ChannelID, "Pong!")
	}
}
