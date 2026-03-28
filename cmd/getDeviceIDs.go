/*
Copyright © 2025 Patrick Buick <patrick.buick@fleetcomplete.com>
This file is part of a CLI application for FleetComplete.
*/
package cmd

import (
	"fc/c+querytool/utilities"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// getDeviceIDsCmd represents the getDeviceIDs command
var getDeviceIDsCmd = &cobra.Command{
	Use:   "getDeviceIDs",
	Short: "This command processes the integer deviceIDs from the command line and optional file.",
	Long: `This command processes the deviceIDs from the command line and optional file.
It sorts and removes duplicates and returns the output in the JSON format used in a devices file.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Process the debug flag
		dmode, err := cmd.Flags().GetBool("debug")
		if err != nil {
			dmode = false
		}
		// Get the devices off of the command line after commands etc - ok, that is just the args..
		if dmode {
			for i := range args {
				fmt.Fprintf(os.Stderr, "\tArgument %d is %s\n", i, args[i])
			}
		}
		//Convert args to integers if people aren't stupid. Don't add them if they are.
		var DeviceIDs []int
		for i := range args {
			thisint, err := strconv.Atoi(args[i])
			if err == nil {
				DeviceIDs = append(DeviceIDs, thisint)
			}
		}
		// Get more deviceIDs from file, if one is specified
		devfilename, err := cmd.Flags().GetString("filename")
		if err == nil {
			DeviceIDs = utilities.GetDeviceIDs(DeviceIDs, devfilename, dmode)
		}
		// Output in the same JSON format so that they can be copied to a file
		ostr := `{
  "deviceids": [
  `
		for i := range DeviceIDs {
			if i < (len(DeviceIDs) - 1) {
				ostr = ostr + fmt.Sprintf("\t%d,\n", DeviceIDs[i])
			} else {
				ostr = ostr + fmt.Sprintf("\t%d\n", DeviceIDs[i])
			}
		}
		ostr = ostr + `  ]
}`
		fmt.Fprintf(os.Stderr, "%s\n", ostr)
	},
}

func init() {
	rootCmd.AddCommand(getDeviceIDsCmd)

	// Here you will define your flags and configuration settings.

	getDeviceIDsCmd.PersistentFlags().Bool("debug", false, "Debug flag - not required, if not present, defaults to false, if present, becomes true. Can be set with = as well.")
	getDeviceIDsCmd.PersistentFlags().String("filename", "", "Devices file - not required, in JSON format with array named deviceids. Adds to the device ids on the end of the command line.")
}
