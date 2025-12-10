package main

import (
	"fmt"
	"os"

	"github.com/skip2/go-qrcode"
)

func main(){
	args := os.Args[1:]
	if len(args) < 1{
		fmt.Println("Usage: qrgen <data>")
		return
	}


	data := args[0]
	qr, err := qrcode.New(data,qrcode.High)
	if err != nil{
		fmt.Println("Error generating QR code:", err)
		return
	}
	fmt.Println(qr.ToSmallString(false))
	println("Generating QR code for data:", data)
}