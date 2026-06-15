package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"redis.demo/common/message"
	"redis.demo/common/utils"
)

// Get and process messages
func process(conn net.Conn) {
	defer conn.Close()
	var user User
	// Read messages sent by client
	for {
		mes, err := utils.ReadPkg(conn)
		if err != nil {
			if err == io.EOF {
				fmt.Println("Peer closed connection, exiting")
				userManager.DeleteOnlineUser(user)
				fmt.Println(user)
				NotifyUsers(user.UserId, user.UserName, message.UserOffline)
				return
			}
			userManager.DeleteOnlineUser(user)
			fmt.Println(user)
			NotifyUsers(user.UserId, user.UserName, message.UserOffline)
			fmt.Println("readPkg err =", err)
			return
		}
		if user == (User{}) {
			user, err = serverProssMessage(conn, &mes)
		} else {
			_, err = serverProssMessage(conn, &mes)
		}
		if err != nil {
			fmt.Println("serverProcessMessage err =", err)
		}
	}
}

// Dispatch based on message type
func serverProssMessage(conn net.Conn, mes *message.Message) (user User, err error) {
	switch mes.Type {
	case message.LoginMessageType:
		// Handle login
		user, err = ServerProcessLogin(conn, mes)
		if err != nil {
			fmt.Println("ServerProcessLogin err")
			return
		}
	case message.RegisterMessageType:
		// Handle registration
		err = ServerProcessRegister(conn, mes)
		if err != nil {
			fmt.Println("ServerProcessRegister err")
			return
		}
	case message.SmsMessageType:
		// Handle user-sent message
		err = SendMessageToUsers(mes)
		if err != nil {
			fmt.Println("SendMessageToUsers err")
			return
		}
	case message.SmsRecordType:
		// Return message records to user
		smsMessages, err := MyMessageDao.getMessages()
		if err != nil {
			fmt.Println("MyMessageDao.getMessages err")
			return User{}, err
		}
		records := message.SmsRecord{Records: smsMessages}
		recordsData, err := json.Marshal(records)
		if err != nil {
			fmt.Println("json.Marshal recordsData err")
			return User{}, err
		}

		msg := message.Message{Type: message.SmsRecodeResultType, Data: string(recordsData)}
		msgData, err := json.Marshal(msg)
		if err != nil {
			fmt.Println("json.Marshal msgData err")
			return User{}, err
		}
		err = utils.WritePkg(conn, msgData)
		if err != nil {
			return User{}, err
		}
	default:
		err = errors.New("message type does not exist, cannot process")
		return
	}
	return
}
