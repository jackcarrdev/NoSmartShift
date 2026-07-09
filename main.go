package main

import (
	"fmt"
	"os"
)

const LogitechVID = 0x046d

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			runInstall(os.Args[2:])
			return
		case "uninstall":
			runUninstall()
			return
		case "list":
			runList()
			return
		case "console":
			runConsole(os.Args[2:])
			return
		case "-h", "--help", "help":
			usage()
			return
		}
	}

	runService(os.Args[1:])
}

func usage() {
	fmt.Fprintf(os.Stderr, `Usage:
  %s list
  %s install -pid <hex> [-vid <hex>] [-usagepage <hex>] [-index <hex>]
  %s remove
  %s console -pid <hex> [-vid <hex>] [-usagepage <hex>] [-index <hex>]

Example:
  %s list
  %s install -pid b034 -usagepage ff43 -index 01
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}

func runInstall(args []string) {
	c, err := parseConfig("install", args)
	if err != nil {
		usage()
		os.Exit(2)
	}
	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	if err := installService(exePath, c); err != nil {
		fmt.Println("install failed:", err)
		os.Exit(1)
	}
	fmt.Println("service installed")
}

func runUninstall() {
	if err := uninstallService(); err != nil {
		fmt.Println("uninstall failed:", err)
		os.Exit(1)
	}
	fmt.Println("service uninstalled")
}

func runConsole(args []string) {
	c, err := parseConfig("console", args)
	if err != nil {
		usage()
		os.Exit(2)
	}
	stop := make(chan struct{})
	runLoop(c, stdoutLogger{}, stop)
}

func runService(args []string) {
	c, err := parseConfig("service", args)
	if err != nil {
		if elog, oerr := openEventLogQuiet(); oerr == nil {
			elog.Error(1, fmt.Sprintf("bad service arguments: %v", err))
			elog.Close()
		}
		os.Exit(1)
	}
	if err := runAsService(c); err != nil {
		os.Exit(1)
	}
}
