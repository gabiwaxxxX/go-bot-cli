/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/gabiwaxxxX/bot-cli/discord"
	"github.com/spf13/cobra"
)

// dipTrackingCmd represents the dipTracking command
var dipTrackingCmd = &cobra.Command{
	Use:   "dip-tracking",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := os.Stat("./ids.txt"); os.IsNotExist(err) {
			os.Create("./ids.txt")
		}
		discord.MyBotDiscord()
	},
}

func init() {
	rootCmd.AddCommand(dipTrackingCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// dipTrackingCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// dipTrackingCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
