package main

import (
	"flag"
	"io"
	"log"
	"net"
)

func main() {
	addr := flag.String("addr", ":25565", "echo listen addr")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("[mc] listening %s", *addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			log.Printf("[mc] conn from %s", c.RemoteAddr())
			io.Copy(c, c) // 回显
			log.Printf("[mc] conn closed %s", c.RemoteAddr())
		}(conn)
	}
}
