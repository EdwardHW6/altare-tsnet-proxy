package main

import (
	"io"
	"log"
	"net"
	"os"

	"github.com/armon/go-socks5"
	"tailscale.com/tsnet"
)

func main() {
	target := os.Getenv("TARGET")
	if target == "" {
		target = "127.0.0.1:30879"
	}
	s := &tsnet.Server{
		Hostname: "altare-muse",
		Dir:      "/root/tsnet-state",
	}
	defer s.Close()

	// SOCKS5 proxy on tailnet :1080, egress = this sandbox (Singapore)
	socksLn, err := s.Listen("tcp", ":1080")
	if err != nil {
		log.Fatalf("socks listen: %v", err)
	}
	srv, err := socks5.New(&socks5.Config{})
	if err != nil {
		log.Fatalf("socks config: %v", err)
	}
	go func() {
		log.Printf("socks5 listening on tailnet :1080")
		if err := srv.Serve(socksLn); err != nil {
			log.Printf("socks serve: %v", err)
		}
	}()

	ln, err := s.Listen("tcp", ":22")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("tsnet proxy listening on tailnet :22 -> %s", target)
	for {
		c, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			d, err := net.Dial("tcp", target)
			if err != nil {
				log.Printf("dial target: %v", err)
				return
			}
			defer d.Close()
			go io.Copy(d, c)
			io.Copy(c, d)
		}(c)
	}
}
