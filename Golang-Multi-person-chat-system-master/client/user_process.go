package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"redis.demo/common/message"
	"redis.demo/common/utils"
)

// login handles user login
func login(id int, password string) error {
	// Connect to server
	conn, err := net.Dial("tcp", "localhost:9876")
	if err != nil {
		return err
	}
	defer conn.Close()

	// Send message to server
	msg := message.Message{}
	msg.Type = message.LoginMessageType
	// Create a LoginMessage struct
	loginMsg := message.LoginMessage{}
	loginMsg.UserId = id
	loginMsg.UserPwd = password

	// Marshal loginMsg
	data, err := json.Marshal(loginMsg)
	if err != nil {
		return err
	}
	// Assign serialized data to msg
	msg.Data = string(data)

	// Marshal msg, then send to server
	data, err = json.Marshal(msg)
	if err != nil {
		return err
	}

	// Send data
	err = utils.WritePkg(conn, data)
	if err != nil {
		return err
	}

	// Receive data
	msg, err = utils.ReadPkg(conn)
	if err != nil {
		return err
	}
	// Unmarshal the data part of msg
	var loginResult message.LoginResult
	err = json.Unmarshal([]byte(msg.Data), &loginResult)
	if err != nil {
		return err
	}

	if loginResult.Code == 200 {
		for {
			fmt.Println("Login successful!")
			// Initialize online user list
			for _, v := range loginResult.Users {
				if v.UserId == id {
					// Initialize personal info
					currentUser = CorrentUser{Conn: conn, User: v}
					continue
				}
				InsertUser(v)
			}
			// Start goroutine to read messages
			go processServerMessage(conn)
			for {
				showMenu()
			}
		}
	} else {
		fmt.Println(loginResult.Error)
	}

	return nil
}

func register(id int, password string, name string) error {
	// Connect to server
	conn, err := net.Dial("tcp", "localhost:9876")
	if err != nil {
		return err
	}
	defer conn.Close()

	registerMessage := message.RegisterMessage{UserId: id, UserPwd: password, UserName: name}
	// Marshal account and password data
	data, err := json.Marshal(registerMessage)
	if err != nil {
		return err
	}

	msg := message.Message{Type: message.RegisterMessageType, Data: string(data)}

	// Marshal message to send
	msgData, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Send to server
	err = utils.WritePkg(conn, msgData)
	if err != nil {
		return err
	}

	// Read data
	msg, err = utils.ReadPkg(conn)
	if err != nil {
		return err
	}
	// Unmarshal
	var registerResult message.RegisterResult
	err = json.Unmarshal([]byte(msg.Data), &registerResult)
	if err != nil {
		return err
	}

	if registerResult.Code == 200 {
		fmt.Println("Registration successful, you can log in")
	} else {
		return errors.New(registerResult.Error)
	}
	return nil
}

func showMenu() {
	fmt.Println("\t\t1. Show online users")
	fmt.Println("\t\t2. Send message")
	fmt.Println("\t\t3. Message history")
	fmt.Println("\t\t4. Exit")
	fmt.Println("\t\tPlease choose (1-4):")
	key := 0
	for !(key >= 1 && key <= 4) {
		_, err := fmt.Scanf("%d\n", &key)
		if err != nil {
			fmt.Println("Invalid input, please try again")
		}
	}
	switch key {
	case 1:
		showOnlineUser()
	case 2:
		fmt.Println("Enter the message to send")
		var content string
		for _, err := fmt.Scanf("%s\n", &content); err != nil; _, err = fmt.Scanf("%s\n", &content) {
			fmt.Println("Invalid input, please try again")
			fmt.Println("Enter the message to send")
		}
		err := SendMessage(content)
		if err != nil {
			fmt.Println("SendMessage err =", err)
		}
	case 3:
		err := getMessageRecordRequest()
		if err != nil {
			fmt.Println("getMessageRecord err =", err)
		}
	case 4:
		os.Exit(0)
	default:
		fmt.Println("Invalid input, please try again")
	}
}
