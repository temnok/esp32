package tests

import (
	"github.com/stretchr/testify/assert"
	"github.com/temnok/esp32/check"
	"github.com/temnok/esp32/conn/debug"
	"testing"
)

func TestHartResetHalt(t *testing.T) {
	defer check.RecoverAndPrintStack(t.Fatal)

	debug.Session(func(conn *debug.Conn) {
		assert.Equal(t, 2, conn.HartCount())

		conn.HartResetAndHalt(0)
	})
}
