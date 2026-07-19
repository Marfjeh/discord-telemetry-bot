package discord

import (
	"log"
	"regexp"

	"github.com/bwmarrin/discordgo"

	"git.oewoe.nl/marf/discord-telemetry-bot/internal/storage"
)

// customEmojiRe matches Discord custom emoji in message content, e.g.
// <:name:123456789012345678> or <a:name:123456789012345678> for animated ones.
var customEmojiRe = regexp.MustCompile(`<(a?):(\w+):(\d+)>`)

func NewMessageCreateHandler(store *storage.Store) func(*discordgo.Session, *discordgo.MessageCreate) {
	return func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.Bot || m.GuildID == "" {
			return
		}

		matches := customEmojiRe.FindAllStringSubmatch(m.Content, -1)
		for _, match := range matches {
			animated := match[1] == "a"
			name, id := match[2], match[3]
			if err := store.IncrementMessageUsage(m.GuildID, id, name, animated); err != nil {
				log.Printf("failed to record message emoji usage: %v", err)
				continue
			}
			log.Printf("recorded message emoji %q (id=%s) in guild %s", name, id, m.GuildID)
		}
	}
}

func NewReactionAddHandler(store *storage.Store) func(*discordgo.Session, *discordgo.MessageReactionAdd) {
	return func(s *discordgo.Session, r *discordgo.MessageReactionAdd) {
		if r.GuildID == "" || r.Emoji.ID == "" {
			// Skip DMs and standard (unicode) emoji reactions.
			return
		}

		if err := store.IncrementReactionUsage(r.GuildID, r.Emoji.ID, r.Emoji.Name, r.Emoji.Animated); err != nil {
			log.Printf("failed to record reaction emoji usage: %v", err)
			return
		}

		log.Printf("recorded reaction emoji %q (id=%s) in guild %s", r.Emoji.Name, r.Emoji.ID, r.GuildID)
	}
}
