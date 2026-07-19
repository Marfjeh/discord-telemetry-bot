package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"

	"git.oewoe.nl/marf/discord-telemetry-bot/internal/discord"
	"git.oewoe.nl/marf/discord-telemetry-bot/internal/storage"
)

func main() {
	_ = godotenv.Load() // optional .env file; ignore if absent

	token := os.Getenv("DISCORD_BOT_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_BOT_TOKEN environment variable is required")
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "emoji_usage.db"
	}

	store, err := storage.OpenStore(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer store.Close()

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("failed to create discord session: %v", err)
	}

	session.Identify.Intents = discordgo.IntentsGuildMessages |
		discordgo.IntentsGuildMessageReactions |
		discordgo.IntentsMessageContent

	session.AddHandler(discord.NewMessageCreateHandler(store))
	session.AddHandler(discord.NewReactionAddHandler(store))
	session.AddHandler(discord.NewInteractionCreateHandler(store))

	if err := session.Open(); err != nil {
		log.Fatalf("failed to open discord connection: %v", err)
	}
	defer session.Close()

	// Register slash commands. Set DISCORD_GUILD_ID during development for
	// instant (guild-scoped) command updates; leave unset for global commands,
	// which can take up to an hour to propagate.
	guildID := os.Getenv("DISCORD_GUILD_ID")
	registered := make([]*discordgo.ApplicationCommand, len(discord.Commands))
	for idx, cmd := range discord.Commands {
		created, err := session.ApplicationCommandCreate(session.State.User.ID, guildID, cmd)
		if err != nil {
			log.Fatalf("failed to register command %q: %v", cmd.Name, err)
		}
		registered[idx] = created
	}

	log.Println("Hhuki Bot is running. Press Ctrl+C to exit.")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down...")
}
