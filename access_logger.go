package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

const accessLogFile = "access.log"

type AccessLog struct {
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	IP        string    `json:"ip"`
	Action    string    `json:"action"` // "login", "logout", "list", "upload", "download", "delete", etc.
	Resource  string    `json:"resource"` // file path or endpoint
	Details   string    `json:"details,omitempty"`
	Success   bool      `json:"success"`
}

type AccessLogger struct {
	mu   sync.Mutex
	file *os.File
}

var accessLogger *AccessLogger

func initAccessLogger() error {
	f, err := os.OpenFile(accessLogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	accessLogger = &AccessLogger{
		file: f,
	}

	return nil
}

func (al *AccessLogger) Log(entry AccessLog) {
	if al == nil {
		return
	}

	al.mu.Lock()
	defer al.mu.Unlock()

	entry.Timestamp = time.Now()

	data, err := json.Marshal(entry)
	if err != nil {
		fmt.Printf("Error marshalling access log: %v\n", err)
		return
	}

	al.file.Write(data)
	al.file.Write([]byte("\n"))
	al.file.Sync()
}

func (al *AccessLogger) Close() {
	if al != nil && al.file != nil {
		al.file.Close()
	}
}

// Helper functions for common log entries
func logUserLogin(userID, username, ip string, success bool) {
	if accessLogger != nil {
		accessLogger.Log(AccessLog{
			UserID:   userID,
			Username: username,
			IP:       ip,
			Action:   "login",
			Success:  success,
		})
	}
}

func logUserLogout(userID, username, ip string) {
	if accessLogger != nil {
		accessLogger.Log(AccessLog{
			UserID:   userID,
			Username: username,
			IP:       ip,
			Action:   "logout",
			Success:  true,
		})
	}
}

func logFileAccess(userID, username, ip, action, resource string, success bool, details string) {
	if accessLogger != nil {
		accessLogger.Log(AccessLog{
			UserID:   userID,
			Username: username,
			IP:       ip,
			Action:   action,
			Resource: resource,
			Details:  details,
			Success:  success,
		})
	}
}
