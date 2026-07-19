package discord

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"git.oewoe.nl/marf/discord-telemetry-bot/internal/storage"
)

const defaultStatsLimit = 10
const maxStatsLimit = 100

var Commands = []*discordgo.ApplicationCommand{
	{
		Name:        "emojistats",
		Description: "Show this server's most-used custom emoji",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "limit",
				Description: "How many emoji to show (default 10, max 100)",
				Required:    false,
				MinValue:    intPtr(1),
				MaxValue:    maxStatsLimit,
			},
		},
	},
}

func NewInteractionCreateHandler(store *storage.Store) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}

		data := i.ApplicationCommandData()
		if data.Name != "emojistats" {
			return
		}

		if i.GuildID == "" {
			respond(s, i, "This command can only be used in a server.")
			return
		}

		limit := defaultStatsLimit
		for _, opt := range data.Options {
			if opt.Name == "limit" {
				limit = int(opt.IntValue())
			}
		}
		if limit < 1 {
			limit = defaultStatsLimit
		}
		if limit > maxStatsLimit {
			limit = maxStatsLimit
		}

		stats, err := store.TopEmojis(i.GuildID, limit)
		if err != nil {
			respond(s, i, "Something went wrong reading emoji stats.")
			return
		}
		if len(stats) == 0 {
			respond(s, i, "No custom emoji usage has been tracked yet.")
			return
		}

		var b strings.Builder
		b.WriteString("**Top emoji usage**\n")
		for idx, st := range stats {
			fmt.Fprintf(&b, "%d. %s — **%d** uses (%d in messages, %d as reactions)\n",
				idx+1, st.Formatted(), st.Total(), st.MessageCount, st.ReactionCount)
		}

		respond(s, i, b.String())
	}
}

func respond(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
		},
	})
}

func intPtr(f float64) *float64 {
	return &f
}
