package main

import (
"fmt"
"bufio"
"strings"
"os"
)

type User struct{
	Firstname string
	Lastname string
	Email string
	Password string
}
var users []User  

func main () {

	users = []User{}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Simple Login/Register System ===")  
		fmt.Println("1. Register")  
		fmt.Println("2. Login")  
		fmt.Println("3. Forgot Password")  
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")  

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		if choice == "1" {
			register(reader)
		} else if choice == "2" {
			login(reader)
		} else if choice == "3" {
			// forgotPassword()
		} else if choice == "0" {
            os.Exit(0)
		} else {
			fmt.Println("Invalid Choice")
		}
		
	}

}

	func register (reader *bufio.Reader) {

		fmt.Println("selamat datang di menu register!")
		fmt.Println("silakan masukkan nama depan Anda")

		firstname, _ := reader.ReadString('\n') 
		firstname = strings.TrimSpace(firstname) 

		fmt.Println("silakan masukkan nama belakang Anda")
		lastname, _ := reader.ReadString('\n')
		lastname = strings.TrimSpace(lastname) 

		fmt.Println("Silakan masukkan email Anda")
		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email) 

		fmt.Println("masukkan password")
		password, _ := reader.ReadString('\n')
		password = strings.TrimSpace(password) 

		fmt.Println("ulangi password")
		passwordRepeat, _ := reader.ReadString('\n')
		passwordRepeat = strings.TrimSpace(passwordRepeat) 

		if passwordRepeat != password {
			fmt.Println("password tidak sesuai")
			return
		}

        newUser := User{
			Firstname : firstname,
			Lastname : lastname,
			Email : email,
			Password: password,
		}

		users = append(users, newUser)

		fmt.Println("data user yang tersimpan", users)

	}

	func login (reader *bufio.Reader) {
		
		fmt.Println("selamat datang di menu login!")
		fmt.Println("masukkan email")

		emailInput, _ := reader.ReadString('\n')
		emailInput = strings.TrimSpace(emailInput)
		fmt.Println("emailnya", emailInput)

		fmt.Println("masukkan password")

		passwordInput, _ := reader.ReadString('\n')
		passwordInput = strings.TrimSpace(passwordInput)
		fmt.Println("password", passwordInput)

		user := authenticate(emailInput, passwordInput)

		if user != nil {
			fmt.Printf("login berhasil! selamat datang %s %s/n", user.Firstname, user.Lastname)
		} else {
			fmt.Println("login gagal! pastikan credential yang Anda berikan valid")
		}

	}

	func authenticate(email, password string) *User {  
	for i := range users {  
		if users[i].Email == email && users[i].Password == password {  
			return &users[i] 
		}  
	}  
	return nil  
}  