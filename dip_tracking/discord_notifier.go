package dip_tracking

import (
	"fmt"
	"io/ioutil"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	gosxnotifier "github.com/deckarep/gosx-notifier"
)

const chanID = "1049773736716406864"

type DipAlert struct {
	Id             string
	Name           string
	PairAddr       string
	Url            string
	PriceChange5m  string
	PriceChange1h  string
	PriceChange6h  string
	PriceChange24h string
	ReserveUSD     string
	SwapCount24h   int
}

type DiscordNotifier struct {
	Session *discordgo.Session
}

func (n *DiscordNotifier) Notify(alert DipAlert) {
	ids := ReadFromFile()
	if contains(ids, alert.Id) {
		fmt.Println("already sent", alert.Id)
		return
	}

	note := gosxnotifier.NewNotification("Check token dipping app!")
	note.Title = "It's money making time 💰"
	note.Sound = gosxnotifier.Basso
	note.Link = alert.Url
	if err := note.Push(); err != nil {
		log.Println("Uh oh!")
	}

	embed := &discordgo.MessageEmbed{
		Author:      &discordgo.MessageEmbedAuthor{},
		Color:       0x00ff00,
		Description: "New dip found",
		Fields: []*discordgo.MessageEmbedField{
			{Name: "5 m", Value: alert.PriceChange5m, Inline: true},
			{Name: "1 H", Value: alert.PriceChange1h, Inline: true},
			{Name: "6 h", Value: alert.PriceChange6h, Inline: true},
			{Name: "24 h", Value: alert.PriceChange24h, Inline: true},
			{Name: "Liquidty", Value: alert.ReserveUSD, Inline: false},
			{Name: "Swap count 24h", Value: strconv.Itoa(alert.SwapCount24h), Inline: false},
			{Name: "Dexscreener", Value: alert.Url, Inline: false},
		},
		Timestamp: time.Now().Format(time.RFC3339),
		Title:     alert.Name,
	}

	n.Session.ChannelMessageSendEmbed(chanID, embed)

	dataRegisterd, err := ioutil.ReadFile("./ids.txt")
	if err != nil {
		fmt.Println("File reading error", err)
		return
	}

	newData := string(dataRegisterd) + alert.Id + "\n"
	if err := ioutil.WriteFile("./ids.txt", []byte(newData), 0644); err != nil {
		fmt.Println("File writing error", err)
		return
	}
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

func ReadFromFile() []string {
	data, err := ioutil.ReadFile("./ids.txt")
	if err != nil {
		fmt.Println("File reading error", err)
		return nil
	}

	var ids []string
	for _, line := range strings.Split(string(data), "\n") {
		ids = append(ids, line)
	}
	return ids
}
