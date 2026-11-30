package dtm

import (
	"github.com/temnok/esp32/conn/tap"
)

func Session(block func(*Conn)) {
	tap.Session(func(tap *tap.Conn) {
		conn := &Conn{tap}

		conn.initialize()

		block(conn)
	})
}
