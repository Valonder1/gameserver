package main

import (
	"bytes"
	"log"
	"log/slog"
	"net"
	"os"
)

var (
	Logger = slog.Default()
)

// incoming
var (
	newPlayer int = 1
)

// outgoing
var (
	initNewPlayer int = 1
)

var actifPlayer []Player

func main() {

	Logger.Info("Version")
	status := main2()
	os.Exit(status)
}

func main2() int {

	addr, err := net.ResolveUDPAddr("udp", "0.0.0.0:8080")
	if err != nil {
		log.Fatal("Couldn’t resolve address:", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		Logger.Info("fff")
	}
	defer conn.Close()

	Logger.Info("start server")
	for {

		buffer := make([]byte, 1024) // innerhalb der Schleife
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			Logger.Error("ReadFromUDP error", "err", err)
			continue
		}
		go handelPackage(conn, clientAddr, buffer[:n])

	}
}

func handelPackage(conn *net.UDPConn, clientAddr *net.UDPAddr, msg []byte) {
	Logger.Info("New Req")
	switch int(msg[0]) {
	case newPlayer:
		addPlayer(conn, clientAddr, msg)
	}
}

func broadCast(conn *net.UDPConn, msg []byte) {
	for _, player := range actifPlayer {
		conn.WriteToUDP(msg, player.Addr)
	}
}

func addPlayer(conn *net.UDPConn, clientAddr *net.UDPAddr, msg []byte) {
	x := msg[1] + 2
	name := string(msg[2:x])

	id := float32(1)

	actifPlayer = append(actifPlayer, Player{Id: id, Name: name, Addr: clientAddr})

	buf := new(bytes.Buffer)
	buf.WriteByte(byte(initNewPlayer))
	buf.WriteByte(byte(id))
	buf.WriteByte(byte(len([]byte(name))))
	buf.Write([]byte(name))

	Logger.Info("Added Player")
	broadCast(conn, buf.Bytes())
}
