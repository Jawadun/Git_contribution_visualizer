package main

import (
	"flag"
)

type User struct {
	Uid      string
	Gid      string
	Username string
	Name     string
	HomeDir  string
}

func main() {

	var folder string
	var email string
	flag.StringVar(&folder, "add", "", "add a new folder to scan for git repository")
	flag.StringVar(&email, "email", "yourmail@gmail.com", "the email to scan")
	flag.Parse()

	if folder != "" {
		scan(folder)
		return
	}

	stats(email)
}
