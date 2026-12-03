package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"sockcustody/internal/broker"
)

func main() {
	var (
		socketPath = flag.String("socket", "/run/sockcustody.sock", "unix socket to connect to")
		action     = flag.String("action", "", "action to request")
		argKV      = flag.String("arg", "", "request argument as key=value (repeatable via comma)")
		timeout    = flag.Duration("timeout", 5*time.Second, "connection timeout")
	)
	flag.Parse()

	if *action == "" {
		fmt.Fprintln(os.Stderr, "sockcustodyctl: -action is required")
		os.Exit(2)
	}

	conn, err := net.DialTimeout("unix", *socketPath, *timeout)
	if err != nil {
		log.Fatalf("sockcustodyctl: dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(*timeout))

	req := broker.Request{Action: *action}
	if *argKV != "" {
		req.Args = map[string]string{"arg": *argKV}
	}
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		log.Fatalf("sockcustodyctl: send: %v", err)
	}

	var resp broker.Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		log.Fatalf("sockcustodyctl: receive: %v", err)
	}
	fmt.Println(resp.String())
	if !resp.Allowed {
		os.Exit(1)
	}
}
