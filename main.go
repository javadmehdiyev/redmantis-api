package main

import (
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Asset modeli
type Asset struct {
	Address    string     `json:"address"`
	Hostname   string     `json:"Hostname"`
	Os         string     `json:"Os"`
	Type       string     `json:"Type"`
	Hardware   string     `json:"Hardware"`
	MacVendor  string     `json:"Mac_vendor"`
	Mac        string     `json:"Mac"`
	Screenshot string     `json:"screenshot"`
	Date       time.Time  `json:"Date"`
	Ports      []Port     `json:"Ports"`
	CredTest   []CredTest `json:"credtest"`
}

// Port modeli
type Port struct {
	Number  int    `json:"number"`
	Service string `json:"service"`
	Banner  string `json:"Banner"`
}

// CredTest modeli
type CredTest struct {
	ServiceToTest string `json:"serviceToTest"`
	IsSuccess     bool   `json:"isSuccess"`
}

// AssetList modeli
type AssetList struct {
	TotalAssets int     `json:"total_assets"`
	CurrentPage int     `json:"current_page"`
	PageSize    int     `json:"page_size"`
	TotalPages  int     `json:"total_pages"`
	Data        []Asset `json:"data"`
}

// Error modeli
type Error struct {
	Message string `json:"message"`
}

// Numune Data  (Realda Assets.json icerisinden load olunacaqdir)
var assets = []Asset{
	{
		Address:    "192.168.1.10",
		Hostname:   "windows-desktop-01.local",
		Os:         "Windows 11 Pro",
		Type:       "desktop",
		Hardware:   "Dell OptiPlex 7090",
		MacVendor:  "Dell Inc.",
		Mac:        "B4:96:91:12:34:56",
		Screenshot: "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
		Date:       time.Date(2025, time.September, 2, 14, 30, 15, 0, time.UTC),
		Ports: []Port{
			{Number: 135, Service: "dcerpc", Banner: "MS-RPC"},
			{Number: 445, Service: "smb3", Banner: "SMB 3.1.1"},
			{Number: 3389, Service: "rdp", Banner: "Microsoft Terminal Services"},
		},
		CredTest: []CredTest{
			{ServiceToTest: "rdp", IsSuccess: false},
			{ServiceToTest: "smb3", IsSuccess: false},
		},
	},
	{
		Address:    "192.168.1.15",
		Hostname:   "macbook-pro-m2.local",
		Os:         "macOS 14.6",
		Type:       "laptop",
		Hardware:   "MacBook Pro (M2, 2023)",
		MacVendor:  "Apple, Inc.",
		Mac:        "A8:5C:2C:87:65:43",
		Screenshot: "iVBORw0KGgoAAAANSUhEUgAAABAAAAAQCAYAAAAf8/9hAAAABHNCSVQICAgIfAhkiAAAAAlwSFlzAAAAdgAAAHYBTnsmCAAAABl0RVh0U29mdHdhcmUAd3d3Lmlua3NjYXBlLm9yZ5vuPBoAAAFYSURBVDiNpZM9SwNBEIafgxCwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsLGwsA==",
		Date:       time.Date(2025, time.September, 2, 14, 30, 22, 0, time.UTC),
		Ports: []Port{
			{Number: 22, Service: "ssh", Banner: "SSH-2.0-OpenSSH_9.4"},
			{Number: 7000, Service: "airplay", Banner: "AirPlay/550.10"},
			{Number: 5000, Service: "airplay", Banner: "AirTunes/220.68"},
		},
		CredTest: []CredTest{
			{ServiceToTest: "ssh", IsSuccess: false},
		},
	},
	{
		Address:    "192.168.1.20",
		Hostname:   "ubuntu-server-01.local",
		Os:         "Ubuntu 22.04 LTS",
		Type:       "server",
		Hardware:   "HP ProLiant DL380",
		MacVendor:  "Hewlett Packard",
		Mac:        "C4:12:FA:34:56:78",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 31, 10, 0, time.UTC),
		Ports: []Port{
			{Number: 22, Service: "ssh", Banner: "OpenSSH_8.9"},
			{Number: 80, Service: "http", Banner: "Apache/2.4.54"},
		},
		CredTest: []CredTest{
			{ServiceToTest: "ssh", IsSuccess: true},
		},
	},
	{
		Address:    "192.168.1.25",
		Hostname:   "raspberrypi.local",
		Os:         "Raspberry Pi OS",
		Type:       "iot",
		Hardware:   "Raspberry Pi 4",
		MacVendor:  "Raspberry Pi Foundation",
		Mac:        "B8:27:EB:45:67:89",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 32, 5, 0, time.UTC),
		Ports: []Port{
			{Number: 22, Service: "ssh", Banner: "Raspbian SSH"},
			{Number: 8080, Service: "http-alt", Banner: "Node.js Express"},
		},
		CredTest: []CredTest{},
	},
	{
		Address:    "192.168.1.30",
		Hostname:   "android-phone-01.local",
		Os:         "Android 13",
		Type:       "mobile",
		Hardware:   "Samsung Galaxy S23",
		MacVendor:  "Samsung Electronics",
		Mac:        "D4:6E:0E:12:34:56",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 33, 0, 0, time.UTC),
		Ports:      []Port{},
		CredTest:   []CredTest{},
	},
	{
		Address:    "192.168.1.35",
		Hostname:   "printer-hp.local",
		Os:         "HP JetDirect",
		Type:       "printer",
		Hardware:   "HP LaserJet Pro M404",
		MacVendor:  "HP Inc.",
		Mac:        "F4:39:09:87:65:43",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 33, 45, 0, time.UTC),
		Ports: []Port{
			{Number: 9100, Service: "jetdirect", Banner: "HP JetDirect"},
		},
		CredTest: []CredTest{},
	},
	{
		Address:    "192.168.1.40",
		Hostname:   "windows-server-02.local",
		Os:         "Windows Server 2022",
		Type:       "server",
		Hardware:   "Lenovo ThinkSystem SR650",
		MacVendor:  "Lenovo",
		Mac:        "E8:6A:64:12:34:56",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 34, 30, 0, time.UTC),
		Ports: []Port{
			{Number: 3389, Service: "rdp", Banner: "Microsoft Terminal Services"},
			{Number: 80, Service: "http", Banner: "IIS/10.0"},
		},
		CredTest: []CredTest{
			{ServiceToTest: "rdp", IsSuccess: true},
		},
	},
	{
		Address:    "192.168.1.45",
		Hostname:   "smart-tv-lg.local",
		Os:         "webOS 6.0",
		Type:       "tv",
		Hardware:   "LG OLED55CX",
		MacVendor:  "LG Electronics",
		Mac:        "A4:5E:60:12:34:56",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 35, 15, 0, time.UTC),
		Ports: []Port{
			{Number: 8080, Service: "web", Banner: "LG Web Server"},
		},
		CredTest: []CredTest{},
	},
	{
		Address:    "192.168.1.50",
		Hostname:   "synology-nas.local",
		Os:         "DSM 7.2",
		Type:       "nas",
		Hardware:   "Synology DS920+",
		MacVendor:  "Synology Inc.",
		Mac:        "00:11:32:12:34:56",
		Screenshot: "",
		Date:       time.Date(2025, time.September, 2, 14, 36, 0, 0, time.UTC),
		Ports: []Port{
			{Number: 5000, Service: "http", Banner: "Synology Web Assistant"},
			{Number: 22, Service: "ssh", Banner: "OpenSSH_8.9"},
		},
		CredTest: []CredTest{
			{ServiceToTest: "ssh", IsSuccess: true},
		},
	},
}

func main() {
	r := gin.Default()

	// Swagger endpoint
	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// /assets endpointi
	r.GET("/assets", func(c *gin.Context) {
		sizeParam := c.Query("size")
		pageParam := c.Query("page")
		
		var size int = 10 // default page size
		var page int = 1  // default page number
		var err error

		// Parse size parameter
		if sizeParam != "" {
			size, err = strconv.Atoi(sizeParam)
			if err != nil || size < 1 {
				c.JSON(http.StatusBadRequest, Error{Message: "Invalid size parameter"})
				return
			}
		}

		
		if pageParam != "" {
			page, err = strconv.Atoi(pageParam)
			if err != nil || page < 1 {
				c.JSON(http.StatusBadRequest, Error{Message: "Invalid page parameter"})
				return
			}
		}

		totalAssets := len(assets)
		totalPages := (totalAssets + size - 1) / size 
		
		// Offseti Hesablamaq
		offset := (page - 1) * size
		
		// Sehifeni Check ele
		if offset >= totalAssets && totalAssets > 0 {
			c.JSON(http.StatusBadRequest, Error{Message: "Page out of bounds"})
			return
		}

		// Calculate end index
		end := offset + size
		if end > totalAssets {
			end = totalAssets
		}

		// Get paginated data
		var paginatedData []Asset
		if offset < totalAssets {
			paginatedData = assets[offset:end]
		} else {
			paginatedData = []Asset{}
		}

		response := AssetList{
			TotalAssets: totalAssets,
			CurrentPage: page,
			PageSize:    size,
			TotalPages:  totalPages,
			Data:        paginatedData,
		}

		c.JSON(http.StatusOK, response)
	})

	// /assets/{ip}
	r.GET("/assets/:ip", func(c *gin.Context) {
		ip := c.Param("ip")

		ipRegex := regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`)
		if !ipRegex.MatchString(ip) {
			c.JSON(http.StatusBadRequest, Error{Message: "Invalid parameter"})
			return
		}

		for _, asset := range assets {
			if asset.Address == ip {
				c.JSON(http.StatusOK, asset)
				return
			}
		}

		c.JSON(http.StatusNotFound, Error{Message: "Asset not found"})
	})

	r.Run(":8080")
}
