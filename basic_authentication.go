package main

import "fmt"

func basic_auth(){
	var username string = "alexsilva75"
	var password string = "4567891632"

	fmt.Println("Authorization: Basic:", username+":"+password)
}