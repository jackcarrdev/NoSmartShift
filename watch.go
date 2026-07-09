package main

import (
	"fmt"
	"time"

	hid "github.com/sstallion/go-hid"

	"nosmartshift/hidpp"
)

const pollInterval = 2 * time.Second

type logger interface {
	Info(eventID uint32, msg string) error
	Error(eventID uint32, msg string) error
}

type stdoutLogger struct{}

func (stdoutLogger) Info(_ uint32, msg string) error  { fmt.Println("INFO:", msg); return nil }
func (stdoutLogger) Error(_ uint32, msg string) error { fmt.Println("ERROR:", msg); return nil }

func disableSmartShift(c config) error {
	d, err := hidpp.Open(uint16(c.vid), uint16(c.pid), uint16(c.usagePage))
	if err != nil {
		return err
	}
	defer d.Close()

	ss, err := hidpp.NewSmartShift(d, byte(c.deviceIdx))
	if err != nil {
		return err
	}
	return ss.Disable(false)
}

func isTargetPresent(c config) bool {
	found := false
	_ = hid.Enumerate(uint16(c.vid), uint16(c.pid), func(info *hid.DeviceInfo) error {
		if info.UsagePage == uint16(c.usagePage) {
			found = true
		}
		return nil
	})
	return found
}

func applyIfPresent(c config, lg logger, wasPresent *bool) {
	present := isTargetPresent(c)
	if present && !*wasPresent {
		if err := disableSmartShift(c); err != nil {
			lg.Error(2, fmt.Sprintf("failed to disable SmartShift: %v", err))
		} else {
			lg.Info(2, "SmartShift disabled")
		}
	}
	*wasPresent = present
}

func runLoop(c config, lg logger, stop <-chan struct{}) {
	if err := hid.Init(); err != nil {
		lg.Error(1, fmt.Sprintf("hid.Init failed: %v", err))
		return
	}
	defer hid.Exit()

	lg.Info(1, fmt.Sprintf("Watching vid=0x%x pid=0x%x usagepage=0x%x index=0x%x",
		uint64(c.vid), uint64(c.pid), uint64(c.usagePage), uint64(c.deviceIdx)))

	wasPresent := false
	applyIfPresent(c, lg, &wasPresent) // catch the case it's already connected at startup

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			applyIfPresent(c, lg, &wasPresent)
		}
	}
}
