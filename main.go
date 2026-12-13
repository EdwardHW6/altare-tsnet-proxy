package main

import (
	"io"
	"log"
	"net"
	"os"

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
