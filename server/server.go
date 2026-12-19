package main

//go:generate go run scripts/protobuf.go

import (
	"bufio"
	"flag"
	"log/slog"
	"net"
	"os"

	"github.com/FUNKe-a/ray_bomber/server/internal/handlers"
	netio "github.com/FUNKe-a/ray_bomber/server/internal/net_io"
)

func main() {
	setupLogLevel()

	mapDir := flag.String("map-dir", "", "directory containing numbered ASCII map files")
	listen := flag.Bool("listen", false, "allow connections on all IPv4 interfaces (TCP port 6769)")
	flag.Parse()
	if flag.NArg() != 0 {
		slog.Error("Unexpected argument", "argument", flag.Arg(0))
		flag.Usage()
		os.Exit(2)
	}

	room, err := handlers.NewRoom(*mapDir)
	if err != nil {
		slog.Error("Failed to load map rotation", "directory", *mapDir, "err", err)
		os.Exit(1)
	}

	if *mapDir != "" {
		slog.Info("Using map rotation", "directory", *mapDir)
	} else {
		slog.Info("Using default arena with random crates")
	}

	host := "127.0.0.1"
	if *listen {
		host = "0.0.0.0"
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort(host, "6769"))
	if err != nil {
		slog.Error("Failed to listen", "err", err)
		return
	}
	defer ln.Close()

	slog.Info("TCP socket opened", "address", ln.Addr().String())

	messages := make(chan netio.MsgWrapper, 30)
	go room.Run(messages)

	go func() {
		scanner := bufio.NewScanner(os.Stdin)

		slog.Info("Admin console ready. Type 'help' for commands.")

		for scanner.Scan() {
			room.SubmitAdminCommand(scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			slog.Error("Failed to read admin command", "err", err)
		}
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			slog.Error("Failed to accept connection", "err", err)
			continue
		}

		slog.Debug("Client connected", "address", conn.RemoteAddr().String())
		go netio.ServeConnection(conn, messages)
	}
}

func setupLogLevel() {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	handler := slog.NewTextHandler(os.Stdout, opts)
	logger := slog.New(handler)

	slog.SetDefault(logger)
}
