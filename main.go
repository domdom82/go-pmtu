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

func getIPAddr(sa unix.Sockaddr) string {
	switch addr := sa.(type) {
	case *unix.SockaddrInet4:
		return fmt.Sprintf("%d.%d.%d.%d", addr.Addr[0], addr.Addr[1], addr.Addr[2], addr.Addr[3])
	case *unix.SockaddrInet6:
		return fmt.Sprintf("%x:%x:%x:%x:%x:%x:%x:%x",
			uint16(addr.Addr[0])<<8|uint16(addr.Addr[1]),
			uint16(addr.Addr[2])<<8|uint16(addr.Addr[3]),
			uint16(addr.Addr[4])<<8|uint16(addr.Addr[5]),
			uint16(addr.Addr[6])<<8|uint16(addr.Addr[7]),
			uint16(addr.Addr[8])<<8|uint16(addr.Addr[9]),
			uint16(addr.Addr[10])<<8|uint16(addr.Addr[11]),
			uint16(addr.Addr[12])<<8|uint16(addr.Addr[13]),
			uint16(addr.Addr[14])<<8|uint16(addr.Addr[15]))
	default:
		return "unknown"
	}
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
		connFd, sockAddr, err := unix.Accept(fd)
		if err != nil {
			panic(err)
		}
		fmt.Println("Accepted connection from client, fd:", connFd)
		fmt.Println("Client address:", getIPAddr(sockAddr))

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

				if n == 0 {
					// Client closed the connection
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
