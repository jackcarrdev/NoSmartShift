package hidpp

import (
	"fmt"

	hid "github.com/sstallion/go-hid"
)

type DeviceListing struct {
	VendorID     uint16
	ProductID    uint16
	Manufacturer string
	Product      string
	Serial       string
	UsagePage    uint16
	Usage        uint16
	Interface    int
}

func ListDevices(vid uint16) ([]DeviceListing, error) {
	var out []DeviceListing
	err := hid.Enumerate(vid, hid.ProductIDAny, func(info *hid.DeviceInfo) error {
		out = append(out, DeviceListing{
			VendorID:     info.VendorID,
			ProductID:    info.ProductID,
			Manufacturer: info.MfrStr,
			Product:      info.ProductStr,
			Serial:       info.SerialNbr,
			UsagePage:    info.UsagePage,
			Usage:        info.Usage,
			Interface:    info.InterfaceNbr,
		})
		return nil
	})
	return out, err
}

func PrintDevices(devs []DeviceListing) {
	fmt.Printf("%-6s %-6s %-4s %-9s %-30s\n",
		"VID", "PID", "IF#", "Usage", "Product")
	for _, d := range devs {
		fmt.Printf("%#04x %#04x %-4d %#04x/%#02x %-30s\n",
			d.VendorID, d.ProductID, d.Interface, d.UsagePage, d.Usage, d.Product)
	}
}

func IsHIDPPUsagePage(usagePage uint16) bool {
	return usagePage >= 0xFF00
}

func FilterHIDPP(devs []DeviceListing) []DeviceListing {
	var out []DeviceListing
	for _, d := range devs {
		if IsHIDPPUsagePage(d.UsagePage) {
			out = append(out, d)
		}
	}
	return out
}
