package utilities

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/viper"
)

const Lineseparator = "――――――――――――――――――――"

// Checks the error value and does a log and panic if it is non-nil
func Check(e error) {
	if e != nil {
		log.Fatal(e)
		panic(e)
	}
}

// Test if a given file exists
func FileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// Get the executable path for configuration files
func GetExPath() string {
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	expath := filepath.Dir(ex)
	return expath
}

func dumpString2File(fn string, outs string) {
	f, err := os.Create(fn)
	Check(err)
	defer f.Close()
	wr := bufio.NewWriter(f)
	fmt.Fprint(wr, outs)
	wr.Flush()
}

// Takes in an array of integers and searches for the provided integer
func BinarySearch(a []int, search int) (result int, searchCount int) {
	mid := len(a) / 2
	var amidval int = 100000000000
	if len(a) > 0 {
		amidval = a[mid]
	} else {
		amidval = 100000000000
	}
	switch {
	case len(a) == 0:
		result = -1 // not found
	case amidval > search:
		result, searchCount = BinarySearch(a[:mid], search)
	case amidval < search:
		result, searchCount = BinarySearch(a[mid+1:], search)
		if result >= 0 { // if anything but the -1 "not found" result
			result += mid + 1
		}
	default: // a[mid] == search
		result = mid // found
	}
	searchCount++
	return
}

func GetDeviceIDs(extradevices []int, devfilename string, dmode bool) []int {
	//-------------------------
	// Get DeviceIDs from file to add to passed-in values
	//-------------------------
	deviceIDs := extradevices
	if devfilename != "" {
		if dmode {
			fmt.Fprintf(os.Stderr, "\tObtaining Device IDs from file: %s\n", devfilename)
		}
		devViper := viper.New()
		devViper.SetConfigFile(devfilename)
		err := devViper.ReadInConfig()
		if err != nil {
			panic(fmt.Errorf("GetDeviceIDs: fatal error reading devices file: %w", err))
		}
		// Get the remaining deviceIDs
		deviceIDs = append(deviceIDs, devViper.GetIntSlice("deviceids")...)
		if dmode {
			for i := range deviceIDs {
				fmt.Fprintf(os.Stderr, "\t\tDevice %d from list found %d.\n", i+1, deviceIDs[i])
			}
		}
	}
	if len(deviceIDs) == 0 && dmode {
		fmt.Fprintf(os.Stderr, "\tNo DeviceIDs were found.\n")
	}
	deviceIDs = sortDeviceIds(deviceIDs)
	return deviceIDs
}

// Pass a list of ints to be sorted and cleaned to be unique
// INTERNAL
func sortDeviceIds(deviceIDs []int) []int {
	sort.SliceStable(deviceIDs, func(i, j int) bool {
		lhv := deviceIDs[i]
		rhv := deviceIDs[j]
		return lhv < rhv
	})
	deviceIDs = ensureDeviceIdsUnique(deviceIDs)
	return deviceIDs
}

// Pass an already sorted array of ints to have duplicates removed
// INTERNAL
func ensureDeviceIdsUnique(deviceIDs []int) []int {
	var tmparr []int
	for i := range deviceIDs {
		if len(tmparr) > 0 {
			result, _ := BinarySearch(tmparr, deviceIDs[i])
			if result == -1 {
				tmparr = append(tmparr, deviceIDs[i])
			}
		} else {
			tmparr = append(tmparr, deviceIDs[i])
		}
	}
	return tmparr
}

// https://stackoverflow.com/questions/39320371/how-start-web-server-to-open-page-in-browser-in-golang
// openURL opens the specified URL in the default browser of the user.
// func openURL(url string) error {
// 	var cmd string
// 	var args []string

// 	switch runtime.GOOS {
// 	case "windows":
// 		cmd = "cmd"
// 		args = []string{"/c", "start", url}
// 	case "darwin":
// 		cmd = "open"
// 	default: // "linux", "freebsd", "openbsd", "netbsd"
// 		// Check if running under WSL
// 		if isWSL() {
// 			// Use 'cmd.exe /c start' to open the URL in the default Windows browser
// 			cmd = "cmd.exe"
// 			args = []string{"/c", "start", url}
// 		} else {
// 			// Use xdg-open on native Linux environments
// 			cmd = "xdg-open"
// 			args = []string{url}
// 		}
// 	}
// 	if len(args) > 1 {
// 		// args[0] is used for 'start' command argument, to prevent issues with URLs starting with a quote
// 		args = append(args[:1], append([]string{""}, args[1:]...)...)
// 	}
// 	fmt.Fprintf(os.Stderr, "The command is: %s args are: %v\n", cmd, args)
// 	var bob = exec.Command(cmd, args...)
// 	err := bob.Start()
// 	if err != nil {
// 		fmt.Fprint(os.Stderr, "Oh crap, the command failed!\n")
// 	}
// 	return err
// }

// // isWSL checks if the Go program is running inside Windows Subsystem for Linux
// func isWSL() bool {
// 	releaseData, err := exec.Command("uname", "-r").Output()
// 	if err != nil {
// 		return false
// 	}
// 	return strings.Contains(strings.ToLower(string(releaseData)), "microsoft")
// }
