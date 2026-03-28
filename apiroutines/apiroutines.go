package apiroutines

import (
	"encoding/xml"
	"errors"
	"fc/c+querytool/utilities"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/spf13/viper"
)

// The base URL's for the various queries required for operation
const LoginUrl = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/Login"

// const logoutURL = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/Logout"
const DeviceURL = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/GetDeviceInfo"
const GroupURL = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/GetDeviceList"
const GroupListURL = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/GetGroupList"
const GetDevicesForFWUpgradeurl = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/GetDevicesForFWUpgrade"

// const getDevicesforPLUpdateURL = "https://cellocatorplus.pointer.com/CellocatorPlusPublicAPI/Services/CellocatorPlusPublicAPI.svc/XMLService/GetDevicesForPLUpdate"

// We use these structs to marshal the XML response so that it is easier to access the elements
type AuthResponseModel struct {
	Message   string `xml:"message"` // The certificate required for future requests
	State     string `xml:"state"`
	TimeStamp string `xml:"timestamp"`
}

type DeviceResponseModel struct {
	DeviceMessage struct {
		Account                string `xml:"Account"`
		AccountID              string `xml:"AccountId"`
		AssemblyDate           string `xml:"AssemblyDate"`
		CMUID                  uint64 `xml:"CMUID"`
		CurrentFWVersion       uint16 `xml:"CurrentFWVersion"`
		FWStatus               string `xml:"FWStatus"`
		FirstFWVersion         uint16 `xml:"FirstFWVersion"`
		FirstPLVersion         string `xml:"FirstPLVersion"`
		FirstStatusDate        string `xml:"FirstStatusDate"`
		GroupID                uint64 `xml:"GroupID"`
		GroupName              string `xml:"GroupName"`
		Modem                  string `xml:"Modem"`
		PLName                 string `xml:"PLName"`
		ProgStatus             string `xml:"ProgStatus"`
		Prov                   string `xml:"Prov"`
		ProviderId             uint   `xml:"ProviderId"`
		PurchaseOrder          string `xml:"PurchaseOrder"`
		IMSI                   uint64 `xml:"SIMNumber"` // They call it a SIMNumber, but it is really an IMSI not an ICCID
		SerialID               string `xml:"SerialID"`
		ShipmentDate           string `xml:"ShipmentDate"`
		ShipmentTrackingNumber string `xml:"ShipmentTrackingNumber"`
		TesterName             string `xml:"TesterName"`
		TestingDate            string `xml:"TestingDate"`
		WarrantyExpireDate     string `xml:"WarranyExpireDate"`
	} `xml:"message"`
	State     string  `xml:"state"`
	Timestamp float64 `xml:"timestamp"`
}

type ExtendedDeviceResponseModel struct {
	DeviceResponse DeviceResponseModel
	FWName         string
	FWStatus       int
	HWDesc         string
	LastStatusDate string
	DeviceType     string
	FWDuration     uint64
	NewFW          string
	FWReqTime      string
	FWUpdTime      string
}

type UnitModel struct {
	AccountName    string `xml:"AccountName"`
	CMUID          uint64 `xml:"CMUID"`
	FWName         string `xml:"FWName"`
	FWStatus       int    `xml:"FWStatus"`
	GroupInAccount string `xml:"GroupInAccount"`
	GroupName      string `xml:"GroupName"`
	HWDescr        string `xml:"HwDescr"`
	LastStatusDate string `xml:"LastStatusDate"`
	ProgStatus     int    `xml:"ProgStatus"`
	Remark         string `xml:"Remark"`
}

// First parse for this with xml marshalling, then parse the umdlarray as XML with marshalling into an array of UnitModels?
type GroupResponseModel struct {
	GroupMessage struct {
		Umdlarray []UnitModel `xml:"UnitModel"` // XML Array of UnitModels
	} `xml:"message"`
	State     string  `xml:"state"`
	Timestamp float64 `xml:"timestamp"`
}

type UnitFWModel struct {
	CMUID          uint64 `xml:"CMUID"`
	CurrentFW      string `xml:"CurrentFW"`
	DevType        string `xml:"DevType"`
	Duration       uint64 `xml:"Duration"`
	FWStatus       int    `xml:"FWStatus"`
	LastStatusDate string `xml:"LastStatusDate"`
	ModemDescr     string `xml:"ModemDescr"`
	NewFW          string `xml:"NewFW"`
	ReqTime        string `xml:"reqtime"`
	UpdateTime     string `xml:"updatetime"`
}

type FWUpdateResponseModel struct {
	Messages struct {
		Ufwmdlarray []UnitFWModel `xml:"UnitFWModel"`
	} `xml:"message"`
	State     string  `xml:"state"`
	Timestamp float64 `xml:"timestamp"`
}

type ExtendedFWUpdateResponseModel struct {
	FWUpdateResp FWUpdateResponseModel
	GroupID      uint64
}

type ExtendedGroupResponseModel struct {
	GroupResponse GroupResponseModel
	GroupId       uint64
}

type GroupData struct {
	AccountName  string `xml:"AccountName"`
	CreateDate   string `xml:"CreateDate"`
	Description  string `xml:"Description"`
	Id           uint64 `xml:"Id"`
	Name         string `xml:"Name"`
	ProviderName string `xml:"ProviderName"`
	Type         string `xml:"Type"`
	Author       string `xml:"Author"`
	DeviceType   string `xml:"DeviceType"`
	DevicesCount int    `xml:"DevicesCount"`
}

type Message struct {
	Groups []GroupData `xml:"GroupData"`
}

type GroupListResponseModel struct {
	Messages  Message `xml:"message"`
	State     string  `xml:"state"`
	Timestamp float64 `xml:"timestamp"`
}

func LoginAndGetID(dmode bool) string {
	var authresp AuthResponseModel
	var err error
	credV := viper.New()
	credV.SetConfigName("credentials")
	credV.SetConfigType("json")
	credV.AddConfigPath("$HOME\\.querytools\\")
	err = credV.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("LoginAndGetID: fatal error reading credentials config file: %w", err))
	}
	username := credV.Get("c+loginname")
	password := credV.Get("c+loginpassword")
	//-------------------------
	//Start the login process
	//-------------------------
	if dmode {
		fmt.Fprintf(os.Stderr, "\tLogging in: %s\n", username)
	}
	// Setup the login URL
	myurl := fmt.Sprintf("%s?loginName=%s&password=%s", LoginUrl, username, password)
	// Do the request
	resp, err := http.Get(myurl) //Login
	utilities.Check(err)
	certificate := ""
	switch resp.StatusCode {
	case 200: // Status is HTTP OK - we are logged in
		// Read the raw body of the response - in XML
		authRespBytes, err := io.ReadAll(resp.Body)
		utilities.Check(err)
		// Convert the XML Login Response to struct
		err = xml.Unmarshal(authRespBytes, &authresp)
		utilities.Check(err)
		if dmode {
			fmt.Fprintf(os.Stderr, "\tUnmarshalled authresp: Response: %#v\n", authresp)
		}
		if authresp.State == "success" { // We got authorized
			certificate = authresp.Message
			if dmode {
				fmt.Fprintf(os.Stderr, "\tYour ID is: %s", certificate)
			}
		} else {
			fmt.Fprintf(os.Stderr, "\tYou failed to login, check your credentials. AuthResponse '%s'.\n", authresp.State)
			certificate = ""
		}
	default:
		fmt.Fprintf(os.Stderr, "\tYou failed to login due to a web error, check the status code. Status: %d.\n", resp.StatusCode)
		certificate = ""
	}
	return certificate
}

// This should only have to run once since it is global to the account Requires token, accountId to not be nil
func GetGroupListToArray(certificate string, accountId int, groupsList []GroupData, dmode bool) []GroupData {
	var groupsResponse GroupListResponseModel
	// if dmode {
	// 	fmt.Fprintf(os.Stderr, "\n%s\nCreating Group List.\n", utilities.Lineseparator)
	// }
	myurl := fmt.Sprintf("%s?certificate=%s&AccountId=%d", GroupListURL, certificate, accountId)
	// if dmode {
	// 	fmt.Fprintf(os.Stderr, "\n%s\nGroup URL is: %s\n", utilities.Lineseparator, myurl)
	// }
	// Get the groups info
	resp, err := http.Get(myurl) // Request groups info
	utilities.Check(err)
	if resp.StatusCode == 200 { // WE have a successful response
		// if dmode {
		// 	fmt.Fprintf(os.Stderr, "\n%s\nWe got the group information, now to parse it\n", lineseparator)
		// }
		groupRespBytes, err := io.ReadAll(resp.Body)
		utilities.Check(err)
		// if dmode {
		// 	fmt.Fprintf(os.Stderr, "\n%s\nWe read the body of info for groups and got %d bytes\n", lineseparator, len(groupRespBytes))
		// 	// fmt.Fprintf(os.Stderr, "\n%s\nThe body is: %s\n", lineseparator, string(groupRespBytes))
		// 	dumpString2File("groupresp.txt", string(groupRespBytes))
		// }
		err = xml.Unmarshal(groupRespBytes, &groupsResponse)
		utilities.Check(err)
		if dmode {
			fmt.Fprintf(os.Stderr, "\tWe unmarshalled the body of info for groups and got %d items\n", len(groupsResponse.Messages.Groups))
			fmt.Fprintf(os.Stderr, "\tThe structure is:\n%+v\n", groupsResponse)
		}
		if groupsResponse.State == "success" { // We have a successful retrieval
			// if dmode {
			// 	fmt.Fprintf(os.Stderr, "\n%s\nDebugging Getting Groups Info:\n%+v\n", lineseparator, groupsResponse)
			// }
			// We now have the outer group information with the array of GroupData inside
			groupsList = append(groupsList, groupsResponse.Messages.Groups...)
			if dmode {
				fmt.Fprintf(os.Stderr, "\tDebugging Getting Groups Info#2 - got %d groups\n", len(groupsList))
			}
		} else {
			fmt.Fprintf(os.Stderr, "\tnNot a successful groups retrieval: %d\n", resp.StatusCode)
		}
	} else {
		fmt.Fprintf(os.Stderr, "\tNot a successful groups retrieval: %d\n", resp.StatusCode)
	}
	return groupsList
}

// Performs an API call to obtain what they call the device extended information in the API document.
func GetBasicDeviceInfo(certificate string, accountID int, deviceID int, i int, dmode bool) (DeviceResponseModel, error) {
	var deviceResp DeviceResponseModel
	var err error
	if dmode {
		fmt.Fprintf(os.Stderr, "\r\tGetBasicDeviceInfo: Processing deviceid #%d: %d\n", i+1, deviceID)
	}
	// Build the device URL
	myurl := fmt.Sprintf("%s?certificate=%s&AccountId=%d&cmuid=%d", DeviceURL, certificate, accountID, deviceID)
	if dmode {
		fmt.Fprintf(os.Stderr, "\tGetBasicDeviceInfo: Device URL is: %s\n", myurl)
	}
	// Get the device info
	resp, err := http.Get(myurl) // Request device info
	if err == nil {
		if resp.StatusCode == 200 { // WE have a successful response
			if dmode {
				fmt.Fprintf(os.Stderr, "\tGetBasicDeviceInfo: We got device %d's information, now to parse it\n", deviceID)
			}
			deviceRespBytes, err := io.ReadAll(resp.Body)
			if err == nil {
				if dmode {
					fmt.Fprintf(os.Stderr, "\tGetBasicDeviceInfo: We read the body of info for device %d\n%s", deviceID, string(deviceRespBytes))
				}
				err = xml.Unmarshal(deviceRespBytes, &deviceResp)
				if err == nil {
					if deviceResp.State == "success" { // We have a successful retrieval
						return deviceResp, nil
					} else {
						err = errors.New("GetBasicDeviceInfo: unable to unmarshal the response successfully")
						return deviceResp, err
					}
				}
			}
		} else {
			err = errors.New("GetBasicDeviceInfo: Status was not 200")
		}
	}
	return deviceResp, err
}

// Looking for the groupID and if found, return the DeviceType value
func GetDeviceIdfromGroupList(groupsList []GroupData, ID uint64, dmode bool) string {
	if dmode {
		fmt.Fprintf(os.Stderr, "\tGetDeviceIdfromGroupList: Entered getDeviceIdfromGroupList with id: %d and list length %d\n", ID, len(groupsList))
	}
	// fmt.Fprintf(os.Stderr, "\t\tSearching groupsList in GetDeviceIdfromGroupList, length %d\n", len(groupsList))
	for i := range groupsList {
		if dmode {
			fmt.Fprintf(os.Stderr, "\tGetDeviceIdfromGroupList: Looking for ID %d in record %d\n", ID, i)
		}
		if groupsList[i].Id == ID {
			if dmode {
				fmt.Fprintf(os.Stderr, "\tGetDeviceIdfromGroupList: Found a match for ID %d in record %d of %s\n", ID, i, groupsList[i].DeviceType)
			}
			return groupsList[i].DeviceType
		} else {
			if dmode {
				fmt.Fprintf(os.Stderr, "\tGetDeviceIdfromGroupList: No match for ID %d in record %d with ID %d\n", ID, i, groupsList[i].Id)
			}
		}
	}
	return "Device Type Not Found in Groups"
}

func GetDevicesForFWUpgrade(certificate string, accountId int, groupId uint64, dmode bool) *FWUpdateResponseModel {
	myurl := fmt.Sprintf("%s?certificate=%s&accountId=%d&groupId=%d", GetDevicesForFWUpgradeurl, certificate, accountId, groupId)
	var fwResponse FWUpdateResponseModel
	if dmode {
		fmt.Fprintf(os.Stderr, "\tGetFW URl is: %s\n", myurl)
	}
	resp, err := http.Get(myurl)
	if err == nil {
		if resp.StatusCode == 200 {
			fwRespBytes, err := io.ReadAll(resp.Body)
			utilities.Check(err)
			xml.Unmarshal(fwRespBytes, &fwResponse)
			if fwResponse.State == "success" {
				if dmode {
					fmt.Fprint(os.Stderr, "\nGetDeviceForFWUpgrade: We returned a valid structure\n")
				}
				return &fwResponse
			}
		}
	}
	if dmode {
		fmt.Fprint(os.Stderr, "\nGetDeviceForFWUpgrade: We returned an INVALID structure\n")
	}
	return nil
}

// Gets the group information specified by the groupID into groupsInfo NOTE SIDEAFFECT
// Checks for existence before retrieving it
func GetGroupToArray(groupsInfo []ExtendedGroupResponseModel, groupID uint64, certificate string, accountId int, dmode bool) []ExtendedGroupResponseModel {
	// Check to see if it is already there before retrieving it
	var exists bool
	var groupResp GroupResponseModel
	// fmt.Fprintf(os.Stderr, "\t\tSearching through groupsInfo in GetGroupToArray, which is %d long\n", len(groupsInfo))
	for i := range groupsInfo {
		if groupsInfo[i].GroupId == groupID {
			exists = true
			if dmode {
				fmt.Fprintf(os.Stderr, "\tGetGroupToArray: Group %d exists, not added to GroupArray.\n", groupID)
			}
		}
	}
	if !exists {
		fmt.Fprintf(os.Stderr, "\tGetGroupToArray: Group %d does not exist, adding it.\n", groupID)
		// Build the group URL
		myurl := fmt.Sprintf("%s?certificate=%s&AccountId=%d&groupId=%d", GroupURL, certificate, accountId, groupID)
		if dmode {
			fmt.Fprintf(os.Stderr, "\tGetGroupToArray: Group URL is: %s\n", myurl)
		}
		// Get the group info
		resp, err := http.Get(myurl) // Request group info
		if err == nil {
			if resp.StatusCode == 200 { // WE have a successful response
				if dmode {
					fmt.Fprintf(os.Stderr, "\tGetGroupToArray: We got group %d's information, now to parse it\n", groupID)
				}
				groupRespBytes, err := io.ReadAll(resp.Body)
				if err == nil {
					if dmode {
						fmt.Fprintf(os.Stderr, "\tGetGroupToArray: We read the body of info for group %d\n%s", groupID, string(groupRespBytes))
					}
					xml.Unmarshal(groupRespBytes, &groupResp)
					if groupResp.State == "success" { // We have a successful retrieval
						if dmode {
							fmt.Fprintf(os.Stderr, "\tGetGroupToArray: Debugging Getting Group Info:\n%+v\n", groupResp)
						}
					}
					// We now have the outer group information with the array of UnitModels inside
					var em ExtendedGroupResponseModel
					em.GroupId = groupID
					em.GroupResponse = groupResp
					groupsInfo = append(groupsInfo, em)
					return groupsInfo
				}
			} else {
				fmt.Fprintf(os.Stderr, "\tGetGroupToArray: Not a successful group retrieval: %d\n", resp.StatusCode)
			}
		}
	}
	return groupsInfo
}

func FindGroupRecord(groupsInfo []ExtendedGroupResponseModel, groupID uint64, DeviceID uint64) (UnitModel, bool) {
	// fmt.Fprintf(os.Stderr, "\t\tSearching groupsInfo in FindGroupRecord, size: %d\n", len(groupsInfo))
	for i := range groupsInfo {
		if groupsInfo[i].GroupId == groupID {
			for j := range groupsInfo[i].GroupResponse.GroupMessage.Umdlarray {
				if groupsInfo[i].GroupResponse.GroupMessage.Umdlarray[j].CMUID == DeviceID {
					return groupsInfo[i].GroupResponse.GroupMessage.Umdlarray[j], true
				}
			}
		}
	}
	var blank UnitModel
	return blank, false
}

func FindUnitFWRecord(deviceResp DeviceResponseModel, UnitFWModelArray []ExtendedFWUpdateResponseModel) *UnitFWModel {
	for i := range UnitFWModelArray {
		if UnitFWModelArray[i].GroupID == deviceResp.DeviceMessage.GroupID {
			for j := range UnitFWModelArray[i].FWUpdateResp.Messages.Ufwmdlarray {
				if UnitFWModelArray[i].FWUpdateResp.Messages.Ufwmdlarray[j].CMUID == deviceResp.DeviceMessage.CMUID {
					return &UnitFWModelArray[i].FWUpdateResp.Messages.Ufwmdlarray[j]
				}
			}
		}
	}
	return nil
}
