//go:build windows

package main

import (
	"log"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/svc"
)

func isWindowsService() bool {
	ok, err := svc.IsWindowsService()
	return err == nil && ok
}

type handler struct{ cfgPath, listen string }

func (h *handler) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	st <- svc.Status{State: svc.StartPending}
	s := start(h.cfgPath, h.listen)
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for c := range req {
		switch c.Cmd {
		case svc.Interrogate:
			st <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			st <- svc.Status{State: svc.StopPending}
			s.Down(false)
			return false, 0
		}
	}
	return false, 0
}

func runService(cfgPath, listen string) {
	// Log next to the config file, because a service has no console.
	if f, err := os.OpenFile(filepath.Join(filepath.Dir(cfgPath), "gundild.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		log.SetOutput(f)
	} else if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err == nil {
		if f, err := os.OpenFile(filepath.Join(filepath.Dir(cfgPath), "gundild.log"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			log.SetOutput(f)
		}
	}
	if err := svc.Run("Gundil", &handler{cfgPath, listen}); err != nil {
		log.Fatalf("service: %v", err)
	}
}
