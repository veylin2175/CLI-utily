package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	port := flag.String("port", "8000", "port to listen on")
	file := flag.String("file", "data.txt", "file to search in")
	flag.Parse()

	ln, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		_, err = fmt.Fprintf(os.Stderr, "Error listening: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
	defer func(ln net.Listener) {
		err = ln.Close()
		if err != nil {
			return
		}
	}(ln)

	fmt.Printf("Server listening on port %s\n", *port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			_, err = fmt.Fprintf(os.Stderr, "Error accepting connection: %v\n", err)
			if err != nil {
				return
			}
			continue
		}
		go handleConnection(conn, *file)
	}
}

func handleConnection(conn net.Conn, filename string) {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			return
		}
	}(conn)
	pattern, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		_, err = fmt.Fprintf(os.Stderr, "Error reading pattern: %v\n", err)
		if err != nil {
			return
		}
		return
	}
	pattern = strings.TrimSpace(pattern)

	file, err := os.Open(filename)
	if err != nil {
		_, err = fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		if err != nil {
			return
		}
		return
	}
	defer func(file *os.File) {
		err = file.Close()
		if err != nil {
			return
		}
	}(file)

	scanner := bufio.NewScanner(file)
	var results []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			results = append(results, line)
		}
	}

	response := strings.Join(results, "\n")
	_, err = conn.Write([]byte(response + "\n"))
	if err != nil {
		return
	}
}
