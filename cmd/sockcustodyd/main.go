package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"sockcustody/internal/broker"
	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

func main() {
	var (
		socketPath  = flag.String("socket", "/run/sockcustody.sock", "unix socket to listen on")
		policyPath  = flag.String("policy", "/etc/sockcustody/policy.json", "policy file")
		auditPath   = flag.String("audit", "", "append audit events as JSON lines to this file")
		procRoot    = flag.String("proc-root", "", "read process data under this root instead of /proc")
		pollEvery   = flag.Duration("reload-interval", 2*time.Second, "policy file poll interval")
		cacheTTL    = flag.Duration("cache-ttl", 5*time.Second, "decision cache entry lifetime")
		socketMode  = flag.String("socket-mode", "0660", "socket file mode, octal")
		printPolicy = flag.Bool("print-policy", false, "print the policy summary and exit")
	)
	flag.Parse()

	mode, err := parseMode(*socketMode)
	if err != nil {
		log.Fatalf("sockcustodyd: bad socket mode: %v", err)
	}

	doc, err := policy.LoadFile(*policyPath)
	if err != nil {
		log.Fatalf("sockcustodyd: load policy: %v", err)
	}
	if *printPolicy {
		fmt.Printf("default=%s rules=%d actions=%v\n", doc.Default, len(doc.Rules), doc.Actions())
		return
	}

	var sink broker.EventSink
	if *auditPath != "" {
		f, err := os.OpenFile(*auditPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
		if err != nil {
			log.Fatalf("sockcustodyd: open audit log: %v", err)
		}
		defer f.Close()
		sink = broker.NewJSONSink(f)
	}

	audit := broker.NewAuditLog(sink, 256)
	disp := broker.NewDispatcher(audit, *cacheTTL)

	reloader := broker.NewReloader(disp, *policyPath, *pollEvery)
	if err := reloader.Load(); err != nil {
		log.Fatalf("sockcustodyd: install policy: %v", err)
	}
	stop := make(chan struct{})
	defer close(stop)
	go reloader.Run(stop)

	if err := prepareSocket(*socketPath); err != nil {
		log.Fatalf("sockcustodyd: %v", err)
	}
	defer os.Remove(*socketPath)

	ln, err := net.Listen("unix", *socketPath)
	if err != nil {
		log.Fatalf("sockcustodyd: listen: %v", err)
	}
	defer ln.Close()
	if err := os.Chmod(*socketPath, mode); err != nil {
		log.Printf("sockcustodyd: chmod socket: %v", err)
	}

	var procs peer.ProcFS = peer.OSProcFS{}
	if *procRoot != "" {
		procs = peer.DirProcFS{Root: *procRoot}
	}

	srv := broker.NewServer(disp, procs)
	log.Printf("sockcustodyd: listening on %s (policy version %d)", *socketPath, disp.PolicyVersion())
	if err := srv.Serve(ln); err != nil {
		log.Fatalf("sockcustodyd: serve: %v", err)
	}
}

func prepareSocket(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if _, err := os.Lstat(path); err == nil {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove stale socket: %w", err)
		}
	}
	return nil
}

func parseMode(s string) (os.FileMode, error) {
	var v uint32
	if _, err := fmt.Sscanf(s, "%o", &v); err != nil {
		return 0, err
	}
	return os.FileMode(v), nil
}
