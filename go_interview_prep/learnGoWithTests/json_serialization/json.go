package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

func main() {
	user := User{
		FirstName: "John",
		LastName:  "Doe",
		Age:       30,
		Email:     "john.doe@example.com",
		Password:  "password123",
	}
	fmt.Println("================================================")
	jsonUser, err := json.Marshal(user)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(string(jsonUser))

	fmt.Println("================================================")
	var user1 User
	err = json.Unmarshal(jsonUser, &user1)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(user1)

	fmt.Println("================================================")
	var user2 User
	jsonData1 := `{"first_name":"John", "last_name":"Doe", "age":30, "email":"john.doe@example.com", "password":"password123"}`
	reader := strings.NewReader(jsonData1)
	err = json.NewDecoder(reader).Decode(&user2)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(user2)
}
