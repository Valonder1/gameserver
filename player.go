package main

import (
	"gameserver/poscord"
	"net"
	"time"
)

// Player represents a user in the lobby
type Player struct {
	Id   float32
	Name string

	Addr *net.UDPAddr

	// Health Points
	HP float32

	// Position and Rotation
	Pos poscord.Position

	// Last time actif will remove after sometime has to be done. TODO resicling
	Ping time.Time
}
