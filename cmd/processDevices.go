/*
Copyright © 2025 Patrick Buick <patrick.buick@fleetcomplete.com>
This file is part of a CLI application for FleetComplete.
*/
package cmd

import (
	"bufio"
	"encoding/json"
	"fc/c+querytool/apiroutines"
	"fc/c+querytool/utilities"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

const df = "devicefilename"
const of = "outputfilename"

// processDevicesCmd represents the processDevices command
var processDevicesCmd = &cobra.Command{
	Use:   "processDevices",
	Short: "This command gets device information from the Cellocator Portal and outputs it in JSON.",
	Long: `This command gets login information like getID, device information like getDeviceIDs and 
	collects the relevant information from the Cellocator portal and outputs it to JSON in a format easily
	imported to Excel for further analysis or display.`,
	Run: func(cmd *cobra.Command, args []string) {
		const accountId = 5990 // Fixed here since this tool is only for FleetComplete with this accountID though I'm considering a config file now
		var groupsList []apiroutines.GroupData
		// Extended Firmware Update Response Model Array
		var eFWUpdRM []apiroutines.ExtendedFWUpdateResponseModel
		var eFWUpdGroupsChecked []uint64
		var groupsInfo []apiroutines.ExtendedGroupResponseModel
		var edeviceResp apiroutines.ExtendedDeviceResponseModel
		var devices []apiroutines.ExtendedDeviceResponseModel

		// Process the debug mode flag
		dmode, err := cmd.Flags().GetBool("debug")
		if err != nil {
			dmode = false
		}
		//-------------------------
		// Get Devices - copied from the getDeviceIDs
		//-------------------------
		fmt.Fprintf(os.Stderr, "\tObtaining Device IDs\n")
		//Convert args to integers if people provided integers. Don't add them if not.
		var DeviceIDs []int
		for i := range args {
			thisint, err := strconv.Atoi(args[i])
			if err == nil {
				DeviceIDs = append(DeviceIDs, thisint)
			}
		}
		// Get more deviceIDs from file, if one is specified
		devfilename, err := cmd.Flags().GetString(df)
		if err == nil {
			DeviceIDs = utilities.GetDeviceIDs(DeviceIDs, devfilename, dmode)
		}
		//-------------------------
		// Login to the portal - copied from getID
		//-------------------------
		fmt.Fprintf(os.Stderr, "\tLogging in to the C+ Portal\n")
		certificate := apiroutines.LoginAndGetID(dmode)
		//-------------------------
		// Get the list of Groups for this account
		//-------------------------
		fmt.Fprintf(os.Stderr, "\tGetting Group List\n")
		groupsList = apiroutines.GetGroupListToArray(certificate, accountId, groupsList, dmode)
		//-------------------------
		// Process the devices in
		//-------------------------
		for i := range DeviceIDs {
			// incrementstart := time.Now()
			// devstart := incrementstart
			var baseDev apiroutines.DeviceResponseModel
			fmt.Fprintf(os.Stderr, "\r\tProcessing Device %d, %d of %d\n", DeviceIDs[i], i+1, len(DeviceIDs))
			//-------------------------
			// Get Base Device Info
			//-------------------------
			baseDev, err := apiroutines.GetBasicDeviceInfo(certificate, accountId, DeviceIDs[i], i, dmode)
			//TODO: Show elapsed time
			// elapsed := time.Since(incrementstart)
			// fmt.Fprintf(os.Stderr, "\t\tTook %s to GetBasicDeviceInfo\n", elapsed)
			// incrementstart = time.Now()

			//-------------------------
			// Get extended Device Info
			//-------------------------
			if err == nil {
				//-------------------------
				// Check for Firmware Update
				//-------------------------
				// TODO: Once a group has been checked for, it shouldn't be checked *again*. DONE
				// fmt.Fprintf(os.Stderr, "\t\tThe size of eFWUpdRM is %d\n", len(eFWUpdRM))
				// fmt.Fprintf(os.Stderr, "\t\tThe size of eFWUpdGroupsChecked is %d\n", len(eFWUpdGroupsChecked))
				found := false
				for i := range eFWUpdGroupsChecked {
					if eFWUpdGroupsChecked[i] == baseDev.DeviceMessage.GroupID {
						found = true
					}
				}
				// OLD slow code that caused a check every time
				// for i := range eFWUpdRM {
				// 	if eFWUpdRM[i].GroupID == baseDev.DeviceMessage.GroupID {
				// 		found = true
				// 	}
				// }
				if !found {
					thisFWUpgrGroupList := apiroutines.GetDevicesForFWUpgrade(certificate, accountId, baseDev.DeviceMessage.GroupID, dmode)
					if thisFWUpgrGroupList != nil {
						// fmt.Fprintf(os.Stderr, "\t\tthisFWUpgrGroupList is *NOT* nil\n")
						var thisEFWUpgrGroupList apiroutines.ExtendedFWUpdateResponseModel
						thisEFWUpgrGroupList.FWUpdateResp = *thisFWUpgrGroupList
						thisEFWUpgrGroupList.GroupID = baseDev.DeviceMessage.GroupID
						eFWUpdRM = append(eFWUpdRM, thisEFWUpgrGroupList)
					} else {
						// fmt.Fprintf(os.Stderr, "\t\tthisFWUpgrGroupList *IS* nil for Group %d\n", baseDev.DeviceMessage.GroupID)
					}
					eFWUpdGroupsChecked = append(eFWUpdGroupsChecked, baseDev.DeviceMessage.GroupID)
					// fmt.Fprintf(os.Stderr, "\t\tNot found, the *NEW* size of eFWUpdRM is %d\n", len(eFWUpdRM))
				} else {
					// fmt.Fprintf(os.Stderr, "\t\tFound, the size of eFWUpdRM is %d\n", len(eFWUpdRM))
				}
				//TODO: Show elapsed time
				// elapsed = time.Since(incrementstart)
				// fmt.Fprintf(os.Stderr, "\t\tTook %s to Check for firmware update\n", elapsed)
				// incrementstart = time.Now()

				//-------------------------
				// Check for PL update if it worked! I am going to make that another command for now to test whether it is working yet.
				//-------------------------

				//-------------------------
				// Check for, add and grab specific Group Information to obtain LastStatusDate etc
				//-------------------------
				// TODO: Make this more efficient, I don't think I need to do a GetGroupToArray every time... ?? It *DOES* check, but...
				groupsInfo = apiroutines.GetGroupToArray(groupsInfo, baseDev.DeviceMessage.GroupID, certificate, accountId, dmode)
				// TODO: Show elapsed time
				// elapsed = time.Since(incrementstart)
				// fmt.Fprintf(os.Stderr, "\t\tTook %s to GetGroupToArray\n", elapsed)
				// incrementstart = time.Now()

				// TODO: How efficient is this search?
				gr, isok := apiroutines.FindGroupRecord(groupsInfo, baseDev.DeviceMessage.GroupID, baseDev.DeviceMessage.CMUID)
				// TODO: Show elapsed time
				// elapsed = time.Since(incrementstart)
				// fmt.Fprintf(os.Stderr, "\t\tTook %s to FindGroupRecord\n", elapsed)
				// incrementstart = time.Now()

				if !isok { // We did not find the record
					fmt.Fprintf(os.Stderr, "\tDid NOT find the group %d!\n", baseDev.DeviceMessage.GroupID)
					edeviceResp.DeviceResponse = baseDev
					edeviceResp.FWName = "Group Not Found"
					edeviceResp.FWStatus = -1
					edeviceResp.HWDesc = "Group Not Found"
					edeviceResp.LastStatusDate = "Group Not Found"
					edeviceResp.DeviceType = "Group Not Found"
				} else {
					edeviceResp.DeviceResponse = baseDev
					edeviceResp.FWName = gr.FWName
					edeviceResp.FWStatus = gr.FWStatus
					edeviceResp.HWDesc = gr.HWDescr
					edeviceResp.LastStatusDate = gr.LastStatusDate + "Z"
					// TODO: How fast is *this* search?
					edeviceResp.DeviceType = apiroutines.GetDeviceIdfromGroupList(groupsList, edeviceResp.DeviceResponse.DeviceMessage.GroupID, dmode)
				}
				fwr := apiroutines.FindUnitFWRecord(baseDev, eFWUpdRM)
				// TODO: Show elapsed time
				// elapsed = time.Since(incrementstart)
				// fmt.Fprintf(os.Stderr, "\t\tTook %s to FindUnitFWRecord\n", elapsed)
				// incrementstart = time.Now()

				if fwr != nil {
					edeviceResp.FWDuration = fwr.Duration
					edeviceResp.NewFW = fwr.NewFW
					edeviceResp.FWReqTime = fwr.ReqTime
					edeviceResp.FWUpdTime = fwr.UpdateTime
				}
				//-------------------------
				// Add the device to the array
				//-------------------------
				devices = append(devices, edeviceResp)
				// TODO: Show elapsed time
				// elapsed = time.Since(incrementstart)
				// fmt.Fprintf(os.Stderr, "\t\tTook %s to Add Device\n", elapsed)
				// elapsed = time.Since(devstart)
				// fmt.Fprintf(os.Stderr, "\t\tTook %s to Process Device\n\n", elapsed)
			}
		}
		//-------------------------
		// Do the output
		//-------------------------
		outfilename, err := cmd.Flags().GetString(of)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\tError getting the output filename\n")
		} else {
			// Open the file - delay file closure.
			f, err := os.Create(outfilename)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: Was unable to open file %s with error %s\n", outfilename, err.Error())
			} else {
				defer f.Close()
				wr := bufio.NewWriter(f)
				// Write the intro/header
				fmt.Fprint(wr, "{\"Device Records\":[")
				for i := range devices {
					// firstitem := (i == 0)
					lastitem := (i == (len(DeviceIDs) - 1))
					// Write the device record
					jsonF, err := json.Marshal(devices[i])
					if err == nil {
						fmt.Fprintf(wr, "%s", jsonF)
						eol := ""
						if lastitem {
							eol = "\n"
						} else {
							eol = ",\n"
						}
						fmt.Fprint(wr, eol)
					} else {
						fmt.Fprintf(os.Stderr, "Error marshalling structure to JSON: %s\n", err.Error())
					}
				}
				// Write the end of the JSON
				fmt.Fprint(wr, "]}")
				// Flush the file at the end of the loop.
				wr.Flush()
			}
			fmt.Fprintf(os.Stderr, "\tWe found and processed %d devices\n", len(devices))
		}
	},
}

func init() {
	rootCmd.AddCommand(processDevicesCmd)

	processDevicesCmd.PersistentFlags().Bool("debug", false, "Debug flag - not required, if not present, defaults to false, if present, becomes true. Can be set with = as well.")
	processDevicesCmd.PersistentFlags().String(df, "", "Devices file - not required, in JSON format with array named deviceids. Adds to the device ids on the end of the command line.")
	processDevicesCmd.PersistentFlags().String(of, "", "Output file - device information will be output to this file in JSON format. MANDATORY")
	processDevicesCmd.MarkPersistentFlagRequired(of)
}
