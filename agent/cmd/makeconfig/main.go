package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"

	"github.com/andyjsmith/quicksand/agent/config"
)

func main() {
	version := flag.Uint("version", 1, "config version")
	iface := flag.String("iface", "", "network interface")
	sharedDir := flag.String("share", "", "shared files directory")
	output := flag.String("o", "", "output file, or empty for hex to stdout")
	flag.Parse()

	config := &config.Config{
		Version:          uint8(*version),
		NetworkInterface: *iface,
		SharedFilesDir:   *sharedDir,
	}

	confBytes, err := config.Marshal()
	if err != nil {
		panic(err)
	}

	if *output == "" {
		fmt.Println(hex.EncodeToString(confBytes))
	} else {
		err = os.WriteFile(*output, confBytes, 0644)
		if err != nil {
			panic(err)
		}
	}
}
