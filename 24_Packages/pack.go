package main

import (
	"fmt"
	

	"github.com/palash27114/Golang/auth"
	"github.com/palash27114/Golang/session"
	"github.com/palash27114/Golang/session/user"
)

// Topic: Go modules and packages.
// Go organizes code into modules and packages.
//
// STEP 1 — Initialize a module (run in terminal, NOT in Go code):
//
//	go mod init github.com/yourusername/your-repo
//
// This creates go.mod and go.sum.
//
// STEP 2 — Create packages:
// - Each folder with .go files is a package (folder name = package name by convention)
// - package main is the entry point (must have func main)
// - Other packages: package mypkg — import as "your-module/mypkg"
//
// STEP 3 — Import and use:
//
//	import "github.com/yourusername/your-repo/mypkg"
//	mypkg.SomeExportedFunction()
//
// STEP 4 — Add dependencies:
//
//	go get github.com/some/package
//
// STEP 5 — Run or build:
//
//	go run .
//	go build -o myapp .
//

//go mode init github url
// import "fmt"

func main() {
	auth.Loginwithcred("hello","papu")
	fmt.Println(session.GetSession())
	user:=user.User{
		Email: "palash@gmai.com",
		Name: "Papa i am here",

	}
	fmt.Println(user)
	









}
