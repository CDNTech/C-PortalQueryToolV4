/*
Copyright © 2025 Patrick Buick <patrick.buick@fleetcomplete.com>
This file is part of CLI application c+querytool.
*/
package cmd

import (
	"fc/c+querytool/apiroutines"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// getIDCmd represents the getID command
var getIDCmd = &cobra.Command{
	Use:   "getID",
	Short: "This command gets the ID token using your login credentials.",
	Long: `This command gets the ID token using your login credentials.
This token is then used for later GET or POST queries to get information
from the C+ portal. I use this to get the ID to use when testing other queries
within a browser.`,
	Run: func(cmd *cobra.Command, args []string) {
		dmode, err := cmd.Flags().GetBool("debug")
		if err != nil {
			dmode = false
		}
		certificate := apiroutines.LoginAndGetID(dmode)
		fmt.Fprintf(os.Stderr, "\tYour ID is: %s", certificate)
	},
}

func init() {
	rootCmd.AddCommand(getIDCmd)

	// Here you will define your flags and configuration settings.
	getIDCmd.PersistentFlags().Bool("debug", false, "Debug flag - not required, if not present, defaults to false, if present, becomes true. Can be set with = as well.")
}
