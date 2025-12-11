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
	pngPath := CreatePng(data)
	println("PNG image created at", pngPath)
	println("Generating QR code for data:", data)
}


func CreatePng(data string) string{
	  err := qrcode.WriteFile(data, qrcode.Medium, 256, CreateNameFromData(data))
	  if err != nil {
	    fmt.Println("Error creating PNG file:", err)
	  }
	  return CreateNameFromData(data)
}

func CreateNameFromData(data string) string {
	//TODO: sanitize data to create a valid filename
	return fmt.Sprintf("%x.png", data)
}