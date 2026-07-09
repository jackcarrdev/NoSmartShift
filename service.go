package main

import (
	"fmt"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "NoSmartShift"

type serviceHandler struct {
	cfg  config
	elog *eventlog.Log
}

func (h *serviceHandler) Execute(args []string, r <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	s <- svc.Status{State: svc.StartPending}
	stop := make(chan struct{})
	go runLoop(h.cfg, h.elog, stop)
	s <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

loop:
	for {
		req := <-r
		switch req.Cmd {
		case svc.Stop, svc.Shutdown:
			close(stop)
			break loop
		}
	}
	s <- svc.Status{State: svc.StopPending}
	return false, 0
}

func installService(exePath string, c config) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	args := argsFromConfig(c)
	s, err := m.CreateService(serviceName, exePath, mgr.Config{
		DisplayName: "NoSmartShift",
		Description: "Forces Logitech SmartShift ratchet mode off whenever the configured mouse is connected.",
		StartType:   mgr.StartAutomatic,
	}, args...)
	if err != nil {
		return err
	}
	defer s.Close()

	if err := eventlog.InstallAsEventCreate(serviceName, eventlog.Info|eventlog.Error|eventlog.Warning); err != nil {
		fmt.Printf("warning: could not install event log source: %v\n", err)
	}
	return nil
}

func uninstallService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()

	if err := s.Delete(); err != nil {
		return err
	}
	_ = eventlog.Remove(serviceName)
	return nil
}

func openEventLogQuiet() (*eventlog.Log, error) {
	return eventlog.Open(serviceName)
}

func runAsService(c config) error {
	elog, err := eventlog.Open(serviceName)
	if err != nil {
		return err
	}
	defer elog.Close()

	h := &serviceHandler{cfg: c, elog: elog}
	if err := svc.Run(serviceName, h); err != nil {
		elog.Error(1, fmt.Sprintf("svc.Run failed: %v", err))
		return err
	}
	return nil
}
