package main

import (
	"log"

	hid "github.com/sstallion/go-hid"

	"nosmartshift/hidpp"
)

func runList() {
	if err := hid.Init(); err != nil {
		log.Fatal(err)
	}
	defer hid.Exit()

	devs, err := hidpp.ListDevices(uint16(LogitechVID))
	if err != nil {
		log.Fatal(err)
	}

	devs = hidpp.FilterHIDPP(devs)
	if len(devs) == 0 {
		log.Println("no HID++ interfaces found (is the device connected?)")
		return
	}
	hidpp.PrintDevices(devs)
}
