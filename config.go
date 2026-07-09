package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
)

type hexUint uint64

func (h *hexUint) String() string { return fmt.Sprintf("0x%x", uint64(*h)) }

func (h *hexUint) Set(s string) error {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return fmt.Errorf("invalid hex value %q: %w", s, err)
	}
	*h = hexUint(v)
	return nil
}

type config struct {
	vid       hexUint
	pid       hexUint
	usagePage hexUint
	deviceIdx hexUint
}

func defaultConfig() config {
	return config{
		vid:       hexUint(LogitechVID),
		usagePage: 0xff00,
		deviceIdx: 0xff,
	}
}

func parseConfig(name string, args []string) (config, error) {
	c := defaultConfig()
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Var(&c.vid, "vid", "vendor ID in hex (default 046d, Logitech)")
	fs.Var(&c.pid, "pid", "product ID in hex, e.g. b034")
	fs.Var(&c.usagePage, "usagepage", "vendor usage page in hex, e.g. ff43 (default ff00)")
	fs.Var(&c.deviceIdx, "index", "HID++ device index in hex (default ff; use 01-06 behind a receiver)")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if c.pid == 0 {
		return c, fmt.Errorf("-pid is required")
	}
	return c, nil
}

func argsFromConfig(c config) []string {
	return []string{
		"-vid", fmt.Sprintf("0x%x", uint64(c.vid)),
		"-pid", fmt.Sprintf("0x%x", uint64(c.pid)),
		"-usagepage", fmt.Sprintf("0x%x", uint64(c.usagePage)),
		"-index", fmt.Sprintf("0x%x", uint64(c.deviceIdx)),
	}
}
