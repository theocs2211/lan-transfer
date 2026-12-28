package main

import (
	"fmt"
	"net"
	"time"
)

func receiveDiscovery() error {
	addr, err := net.ResolveUDPAddr("udp", ":8081")
	if err != nil {
		return err
	}

	udpConn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	defer func() {
		_ = udpConn.Close()
	}()

	var data [1024]byte

	for {
		n, addr, err := udpConn.ReadFromUDP(data[:])
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}

		if string(data[:n]) == "LAN_TRANSFER_DISCOVER" {
			_, _ = udpConn.WriteToUDP([]byte("LAN_TRANSFER_OFFER"), addr)
		}
	}
}

func sendDiscovery() ([]net.IP, error) {
	ips, err := discoverBroadcast()
	if err != nil {
		return nil, err
	}

	message := []byte("LAN_TRANSFER_DISCOVER")

	udpConn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = udpConn.Close() }()

	for _, ip := range ips {
		remoteAddr := &net.UDPAddr{
			IP:   ip,
			Port: 8081,
		}

		_, _ = udpConn.WriteToUDP(message, remoteAddr)
	}

	var data [1024]byte
	devices := make(map[string]struct{})

	for len(devices) == 0 {
		err = udpConn.SetReadDeadline(time.Now().Add(2 * time.Second))
		if err != nil {
			return nil, err
		}

		for {
			n, addr, err := udpConn.ReadFromUDP(data[:])
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					break
				}
				return nil, err
			}

			if string(data[:n]) == "LAN_TRANSFER_OFFER" {
				devices[addr.IP.String()] = struct{}{}
			}
		}
	}

	var devicesIps []net.IP

	for ip := range devices {
		parsedIP := net.ParseIP(ip)
		if parsedIP != nil {
			devicesIps = append(devicesIps, parsedIP.To4())
		}
	}

	return devicesIps, nil
}

func discoverBroadcast() ([]net.IP, error) {
	ips, err := getValidIPs()
	if err != nil {
		return nil, err
	}

	var broadcasts []net.IP

	for _, ip := range ips {
		var broadcast [4]byte

		for i, ipByte := range ip.IP.To4() {
			maskByte := ip.Mask[i]
			broadcastByte := ipByte | (^maskByte)
			broadcast[i] = broadcastByte
		}

		broadcasts = append(broadcasts, broadcast[:])
	}

	return broadcasts, nil
}

func getValidIPs() ([]*net.IPNet, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var ips []*net.IPNet

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			if ipNet.IP.To4() != nil {
				ips = append(ips, ipNet)
			}
		}
	}

	return ips, nil
}
