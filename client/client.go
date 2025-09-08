package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	pattern := flag.String("pattern", "", "pattern to search for")
	servers := flag.String("servers", "", "comma-separated list of servers")
	flag.Parse()

	if *pattern == "" || *servers == "" {
		_, err := fmt.Fprintln(os.Stderr, "Usage: mygrep -pattern <pattern> -servers <server1,server2,...>")
		if err != nil {
			return
		}
		os.Exit(1)
	}

	serverList := strings.Split(*servers, ",")
	quorum := len(serverList)/2 + 1
	results := make(chan []string)
	errors := make(chan error)

	for _, addr := range serverList {
		go func(addr string) {
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				errors <- err
				return
			}
			defer func(conn net.Conn) {
				err = conn.Close()
				if err != nil {
					return
				}
			}(conn)

			err = conn.SetDeadline(time.Now().Add(2 * time.Second))
			if err != nil {
				return
			}
			_, err = conn.Write([]byte(*pattern + "\n"))
			if err != nil {
				return
			}

			scanner := bufio.NewScanner(conn)
			var lines []string
			for scanner.Scan() {
				lines = append(lines, scanner.Text())
			}
			if err = scanner.Err(); err != nil {
				errors <- err
				return
			}
			results <- lines
		}(addr)
	}

	var allResults []string
	successCount := 0
	for i := 0; i < len(serverList); i++ {
		select {
		case res := <-results:
			allResults = append(allResults, res...)
			successCount++
			if successCount >= quorum {
				for _, line := range allResults {
					fmt.Println(line)
				}
				return
			}
		case err := <-errors:
			_, err = fmt.Fprintf(os.Stderr, "Error from server: %v\n", err)
			if err != nil {
				return
			}
		case <-time.After(3 * time.Second):
			_, err := fmt.Fprintln(os.Stderr, "Timeout reached")
			if err != nil {
				return
			}
			if successCount >= quorum {
				for _, line := range allResults {
					fmt.Println(line)
				}
			} else {
				_, err = fmt.Fprintf(os.Stderr, "Quorum not reached (%d/%d)\n", successCount, quorum)
				if err != nil {
					return
				}
				os.Exit(1)
			}
			return
		}
	}
}
