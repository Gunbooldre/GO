package main

import (
	"fmt"
	"hello/components"
)

func main() {
	u := components.User{
		Name:    "Dias",
		Age:     1,
		Surname: "Kaiypbergen",
	}
	a := components.Application{
		ID:     "123",
		Status: "Approved",
		AppID:  "123",
	}
	tempArr := [4]string{"Dias", "Arman"}
	fmt.Printf("%+v\n", u)
	fmt.Printf("%+v\n", a)
	fmt.Printf("%+v\n", tempArr)
}
