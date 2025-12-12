package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
)

type LogAction struct {
	Action    string    `json:"action"`
	UserID    int       `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
	Status    string    `json:"status"`
}

func LogUserAction(action string, userID int) {
	go func() {
		logAction := LogAction{
			Action:    action,
			UserID:    userID,
			Timestamp: time.Now(),
			Status:    "success",
		}

		logData, err := json.Marshal(logAction)
		if err != nil {
			log.Printf("Error marshaling log: %v", err)
			return
		}

		log.Printf("[AUDIT LOG] %s", string(logData))
	}()
}

func SendNotification(userID int, message string) {
	go func() {
		time.Sleep(10 * time.Millisecond)
		log.Printf("[NOTIFICATION] User ID: %d, Message: %s", userID, message)
	}()
}

func HandleError(err error, context string) {
	go func() {
		log.Printf("[ERROR] Context: %s, Error: %v", context, err)
	}()
}

func FormatLogMessage(level, message string) string {
	return fmt.Sprintf("[%s] %s: %s", time.Now().Format(time.RFC3339), level, message)
}

