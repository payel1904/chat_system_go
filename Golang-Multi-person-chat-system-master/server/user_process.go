package main

import (
	"encoding/json"
	"fmt"
	"net"
	"redis.demo/common/message"
	"redis.demo/common/utils"
)

// ServerProcessLogin handles the login process
func ServerProcessLogin(conn net.Conn, mes *message.Message) (user User, err error) {
	// Extract mes.Data and unmarshal
	var loginMessage message.LoginMessage
	err = json.Unmarshal([]byte(mes.Data), &loginMessage)
	if err != nil {
		return
	}

	var resultMessage message.Message
	resultMessage.Type = message.LoginResultType
	var loginResult message.LoginResult

	user, err = MyUserDao.Login(loginMessage.UserId, loginMessage.UserPwd)
	if err != nil {
		if err == ErrorUserNotExists {
			loginResult.Code = 444
		} else if err == ErrorUserPwd {
			loginResult.Code = 403
		}
		loginResult.Error = err.Error()
	} else {
		loginResult.Code = 200
		fmt.Println(user, "login successful")
		// On successful login, add the user to the online map
		userManager.AddOnlineUser(user, conn)
		// Notify other users
		NotifyUsers(user.UserId, user.UserName, message.UserOnline)
		for onlineUser := range userManager.GetAllOnlineUser() {
			loginResult.Users = append(loginResult.Users,
				message.User{
					UserId:   onlineUser.UserId,
					UserName: onlineUser.UserName,
					Status:   message.UserOnline})
		}
	}

	// Marshal loginResult
	data, err := json.Marshal(loginResult)
	if err != nil {
		return
	}
	resultMessage.Data = string(data)
	// Marshal result and send to client
	data, err = json.Marshal(resultMessage)
	if err != nil {
		return
	}
	// Send message
	err = utils.WritePkg(conn, data)
	return
}

// ServerProcessRegister handles the registration process
func ServerProcessRegister(conn net.Conn, mes *message.Message) error {
	// Extract message.Data
	var user User
	var registerResult message.RegisterResult
	err := json.Unmarshal([]byte(mes.Data), &user)
	if err != nil {
		return err
	}
	err = MyUserDao.Register(&user)
	if err != nil {
		if err == ErrorUserExists {
			registerResult.Code = 444
		} else {
			registerResult.Code = 403
		}
		registerResult.Error = err.Error()
	} else {
		registerResult.Code = 200
		fmt.Println("registration successful")
	}
	// Send result to client
	registerResultData, err := json.Marshal(registerResult)
	if err != nil {
		return err
	}
	resultMessage := message.Message{Type: message.RegisterResultType, Data: string(registerResultData)}
	resultMessageData, err := json.Marshal(resultMessage)
	if err != nil {
		return err
	}
	err = utils.WritePkg(conn, resultMessageData)
	if err != nil {
		return err
	}
	return nil
}

// NotifyUsers notifies other users
func NotifyUsers(userId int, userName string, status int) {
	for onlineUser, conn := range userManager.GetAllOnlineUser() {
		if onlineUser.UserId == userId {
			continue
		}
		// Notify other users
		user := message.User{UserId: userId, UserName: userName, Status: status}
		userData, _ := json.Marshal(user)
		msg := message.Message{Type: message.NotifyUserStatusType, Data: string(userData)}
		msgData, _ := json.Marshal(msg)
		err := utils.WritePkg(conn, msgData)
		if err != nil {
			fmt.Println("NotifyUsers utils.WritePkg err", err)
			return
		}
	}
}

// SendMessageToUsers sends messages to other users
func SendMessageToUsers(msg *message.Message) error {
	msg.Type = message.SmsResultType
	var smsMessage message.SmsMessage
	err := json.Unmarshal([]byte(msg.Data), &smsMessage)
	if err != nil {
		return err
	}
	// Save the record to the database
	err = MyMessageDao.saveMessage(smsMessage)
	if err != nil {
		return err
	}

	msgData, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	for k, v := range userManager.OnlineUsers {
		if k.UserId == smsMessage.UserId {
			continue
		}
		err := utils.WritePkg(v, msgData)
		if err != nil {
			fmt.Printf("send message to user %s fail, err = %v\n", k.UserName, err)
		}
	}
	return nil
}
