/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/gabiwaxxxX/bot-cli/snipe"
	"github.com/spf13/cobra"
)

// snipeCmd represents the snipe command
var snipeCmd = &cobra.Command{
	Use:   "snipe",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		// isMultiple, _ := cmd.Flags().GetBool("multiple")
		// in, _ := cmd.Flags().GetString("in")
		// if in != "" {
		// 	snipe.CallSwapTokenForTokensWithFeeSpe(args[0], in)
		// 	return
		// }
		// // notHP, _ := cmd.Flags().GetBool("honey")
		// // fmt.Println("isMultiple", isMultiple)

		// if isMultiple {
		// 	snipe.CallSwapTokenForTokensWithFeeMultiple(args[0])
		// } else {
		// 	snipe.CallSwapTokenForTokensWithFee(args[0])
		// }
		snipe.BuyFromStart(args[0])
	},
}

func init() {
	rootCmd.AddCommand(snipeCmd)
	snipeCmd.Flags().BoolP("multiple", "m", false, "If you want to buy multiple times")
	snipeCmd.Flags().String("in", "", "Help message for toggle")

	// snipeCmd.Flags().BoolP("honeypot", "h", true, "If you want to test honey pot")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// snipeCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// snipeCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
