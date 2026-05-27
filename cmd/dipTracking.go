/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/gabiwaxxxX/bot-cli/dip_tracking"
	"github.com/gabiwaxxxX/bot-cli/discord"
	"github.com/spf13/cobra"
)

var noDiscord bool

var dipTrackingCmd = &cobra.Command{
	Use:   "dip-tracking",
	Short: "Poll GeckoTerminal trending pools and alert on confirmed dips",
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := os.Stat("./ids.txt"); os.IsNotExist(err) {
			os.Create("./ids.txt")
		}
		if noDiscord {
			dip_tracking.DipTracking(dip_tracking.LogNotifier)
			return
		}
		discord.MyBotDiscord()
	},
}

func init() {
	rootCmd.AddCommand(dipTrackingCmd)
	dipTrackingCmd.Flags().BoolVar(&noDiscord, "no-discord", false, "Run the dip-tracking loop without Discord; print alerts to stdout")
}
