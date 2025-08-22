//go:build linux

package main

import (
	"fmt"
	"golang.org/x/sys/unix"
)

func printTCPInfo(tcpInfo *unix.TCPInfo) {
	fmt.Printf("TCP Info:\n")
	fmt.Printf("  Snd MSS: %d\n", tcpInfo.Snd_mss)
	fmt.Printf("  Rcv MSS: %d\n", tcpInfo.Rcv_mss)
	fmt.Printf("  PMTU: %d\n", tcpInfo.Pmtu)
}

func getTCPInfo(fd int) *unix.TCPInfo {
	tcpInfo, err := unix.GetsockoptTCPInfo(fd, unix.IPPROTO_TCP, unix.TCP_INFO)
	if err != nil {
		panic(err)
	}
	return tcpInfo
}

func main() {

	fmt.Println("Starting TCP PMTU server...")
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_STREAM, 0)
	if err != nil {
		panic(err)
	}

	defer unix.Close(fd)

	fmt.Println("Setting socket options for PMTU discovery...")
	err = unix.SetsockoptInt(fd, unix.IPPROTO_IP, unix.IP_MTU_DISCOVER, unix.IP_PMTUDISC_DO)
	if err != nil {
		panic(err)
	}

	sa := &unix.SockaddrInet4{
		Port: 8080,
	}

	if err := unix.Bind(fd, sa); err != nil {
		panic(err)
	}

	fmt.Println("Listening on port 8080...")
	if err := unix.Listen(fd, 5); err != nil {
		panic(err)
	}
	for {
		connFd, _, err := unix.Accept(fd)
		if err != nil {
			panic(err)
		}
		fmt.Println("Accepted connection from client, fd:", connFd)

		go func(connFd int) {
			for {
				tcpInfo := getTCPInfo(connFd)
				printTCPInfo(tcpInfo)
				mssBuf := make([]byte, tcpInfo.Snd_mss)
				for i := uint32(0); i < tcpInfo.Snd_mss; i++ {
					mssBuf[i] = 'A'
				}

				buf := make([]byte, 1024)
				n, err := unix.Read(connFd, buf)
				if err != nil {
					fmt.Println("Closing connection due to error:", err)
					unix.Close(connFd)
					break
				}

				fmt.Println("Received bytes from client:", n)
				fmt.Println("Sending maximum segment size back to client:", tcpInfo.Snd_mss)

				n, err = unix.Write(connFd, mssBuf)
				if err != nil {
					fmt.Println("Error sending data back to client:", err)
					unix.Close(connFd)
					break
				}
				fmt.Println("Sent", n, "bytes data back to client")
			}
		}(connFd)
	}
}
