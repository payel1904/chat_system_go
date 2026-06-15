package main

import (
	"fmt"
	"os"
)

func main() {
	// Receive user's choice
	key := 0
	for {
		fmt.Println("--------------Welcome to the Multi-User Chat System----------------")
		fmt.Println("\t\t 1 Login to Chat Room")
		fmt.Println("\t\t 2 Register User")
		fmt.Println("\t\t 3 Exit System")
		fmt.Println("\t\t Please choose (1-3):")

		_, err := fmt.Scanf("%d\n", &key)
		if err != nil {
			fmt.Println("Invalid input, please try again")
			continue
		}
		var id int
		var password string
		var name string
		switch key {
		case 1:
			fmt.Println("Login to Chat Room")
			for {
				fmt.Println("Enter User ID")
				for _, err := fmt.Scanf("%d\n", &id); err != nil; _, err = fmt.Scanf("%d\n", &id) {
					fmt.Println("Invalid input format, please try again")
					fmt.Println("Enter User ID")
				}

				fmt.Println("Enter User Password")
				for _, err := fmt.Scanf("%s\n", &password); err != nil; _, err = fmt.Scanf("%s\n", &password) {
					fmt.Println("Invalid input format, please try again")
					fmt.Println("Enter User Password")
				}

				err = login(id, password)
				if err != nil {
					fmt.Println("An error occurred during login:", err)
					continue
				}
				break
			}
		case 2:
			fmt.Println("Register User")
			fmt.Println("Enter Registration ID")
			for _, err := fmt.Scanf("%d\n", &id); err != nil; _, err = fmt.Scanf("%d\n", &id) {
				fmt.Println("Invalid input format, please try again")
				fmt.Println("Enter Registration ID")
			}

			fmt.Println("Enter Registration Password")
			for _, err := fmt.Scanf("%s\n", &password); err != nil; _, err = fmt.Scanf("%s\n", &password) {
				fmt.Println("Invalid input format, please try again")
				fmt.Println("Enter Registration Password")
			}

			fmt.Println("Enter Username")
			for _, err := fmt.Scanf("%s\n", &name); err != nil; _, err = fmt.Scanf("%s\n", &name) {
				fmt.Println("Invalid input format, please try again")
				fmt.Println("Enter Username")
			}

			err := register(id, password, name)
			if err != nil {
				fmt.Println("An error occurred during registration:", err)
				continue
			}
		case 3:
			fmt.Println("Exiting System")
			os.Exit(0)
		default:
			fmt.Println("Invalid choice, please try again")
			continue
		}
	}
}