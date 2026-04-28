package main

import (
	"fmt"
	"os"
	"text/template"
)

func main() {
	vars := map[string]string{
		"locale":   "en_US.UTF-8",
		"language": "en",
		"keymap":   "us",
		"country":  "US",
		"hostname": "foo",
		"domain":   "quicksand.corp",
		"username": "user",
		"password": "password",
	}
	// add custom variables to map (do before adding the above vars so that the above can't be overridden)

	fmt.Println("Generating template")
	tmpl, err := template.ParseFiles("/home/andy/projects/quicksand/image-builder/debian/http/preseed.cfg")
	if err != nil {
		panic(err)
	}
	tmpl.Option("missingkey=error")

	fmt.Println("Executing template")
	err = tmpl.Execute(os.Stdout, vars)
	if err != nil {
		panic(err)
	}
}
