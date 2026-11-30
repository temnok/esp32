package debug

import "github.com/temnok/esp32/conn/dtm"

func Session(block func(*Conn)) {
	dtm.Session(func(dmi *dtm.Conn) {
		block(&Conn{dmi})
	})
}
