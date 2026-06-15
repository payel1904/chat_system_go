package main

import (
	"fmt"
	"redis.demo/common/message"
)

var currentUser CorrentUser
var OnlineUsers = make(map[int]message.User)

// InsertUser adds an online user
func InsertUser(user message.User) {
	OnlineUsers[user.UserId] = user
}

// deleteUser removes an offline user
func deleteUser(userId int) {
	delete(OnlineUsers, userId)
}

// showOnlineUser displays current online users
func showOnlineUser() {
	fmt.Println("Online user list:")
	for _, v := range OnlineUsers {
		fmt.Printf("id: %d, name: %s\n", v.UserId, v.UserName)
	}
}
