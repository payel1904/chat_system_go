package main

import (
	"encoding/json"
	"fmt"
	"net"
	"redis.demo/common/message"
	"redis.demo/common/utils"
)

// Maintain communication with the server
func processServerMessage(conn net.Conn) {
	for {
		msg, err := utils.ReadPkg(conn)
		if err != nil {
			fmt.Println("Failed to read message =", err)
			return
		}
		switch msg.Type {
		case message.NotifyUserStatusType:
			// A user went online or offline
			var user message.User
			err := json.Unmarshal([]byte(msg.Data), &user)
			if err != nil {
				fmt.Println("processServerMessage json.Unmarshal err =", err)
			} else {
				switch user.Status {
				case message.UserOnline:
					InsertUser(user)
				case message.UserOffline:
					deleteUser(user.UserId)
				default:
					fmt.Println("can not resolve user")
				}
			}
		case message.SmsResultType:
			// Received message
			var smsMessage message.SmsMessage
			err := json.Unmarshal([]byte(msg.Data), &smsMessage)
			if err != nil {
				fmt.Println("processServerMessage json.Unmarshal err =", err)
				break
			}
			fmt.Printf("Received message from user %s: %s\n", smsMessage.UserName, smsMessage.Content)
		case message.SmsRecodeResultType:
			// Retrieve message records
			err := getMessageRecordResponse(&msg)
			if err != nil {
				fmt.Println("getMessageRecordResponse err =", err)
				break
			}
		default:
			fmt.Println("Received message =", msg.Data)
		}
	}
}
