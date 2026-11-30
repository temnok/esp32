package tests

import (
	"github.com/stretchr/testify/assert"
	"github.com/temnok/esp32/check"
	"github.com/temnok/esp32/conn/tap"
	"testing"
)

func TestTapIdcode(t *testing.T) {
	defer check.RecoverAndPrintStack(t.Fatal)

	tap.Session(func(conn *tap.Conn) {
		// https://docs.espressif.com/projects/esp-idf/en/stable/esp32c6/api-guides/jtag-debugging/index.html#codecell3
		conn.WriteIR(0x01)

		assert.Equal(t, 0xDC25, conn.ReadDR(32)) // esp32-c6
		//assert.Equal(t, 0x3C25, conn.ReadDR(32)) // esp32-s31
	})
}
