package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"

	"github.com/andyjsmith/quicksand/agent/api/router"
	"github.com/andyjsmith/quicksand/agent/config"
)

func main() {
	logLevel := flag.String("level", "", "log level")
	configFile := flag.String("config", "", "config file")
	flag.Parse()

	if *logLevel != "" {
		var level slog.Level
		err := level.UnmarshalText([]byte(*logLevel))
		if err != nil {
			panic(err)
		}
		slog.SetLogLoggerLevel(level)
	} else {
		// Default is to not log anything
		slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError})))
	}

	err := config.Load(*configFile)
	if err != nil {
		panic(err)
	}

	bindAddr := ""

	if config.Get().NetworkInterface != "" {
		iface, err := net.InterfaceByName(config.Get().NetworkInterface)
		if err != nil {
			panic(fmt.Errorf("failed to get network interface: %w", err))
		}
		addrs, err := iface.Addrs()
		if err != nil {
			panic(fmt.Errorf("failed to get network interface addresses: %w", err))
		}

		var ip net.IP
		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPNet:
				if v.IP.To4() != nil {
					ip = v.IP
				}
			case *net.IPAddr:
				if v.IP.To4() != nil {
					ip = v.IP
				}
			}
		}
		if ip == nil {
			panic("failed to get IP address")
		}

		bindAddr = ip.String()
	} else {
		slog.Warn("Network interface not configured, binding to all interfaces (UNSAFE)")
	}

	r := router.New()

	s := &http.Server{
		Addr:           bindAddr + ":8082",
		Handler:        r,
		MaxHeaderBytes: 2 << 20,
	}

	slog.Info("Listening on " + s.Addr)
	err = s.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
