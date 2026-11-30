package debug

import (
	"fmt"
	"github.com/temnok/esp32/conn/dtm"
)

type Conn struct {
	dtm *dtm.Conn
}

func (c *Conn) HartCount() int {
	c.dtm.Write(dtm.Dmcontrol, 0x3FF<<dtm.DmcontrolHartsello|1<<dtm.DmcontrolDmactive)
	hartselMax := c.dtm.Read(dtm.Dmcontrol) >> dtm.DmcontrolHartsello & 0x3FF

	for i := 0; i <= hartselMax; i++ {
		c.HartSelect(i)

		if c.dtm.Read(dtm.Dmstatus)>>dtm.DmstatusAnynonexistent&1 == 1 {
			return i
		}
	}

	return hartselMax
}

func (c *Conn) HartSelect(i int) {
	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|1<<dtm.DmcontrolDmactive)
}

func (c *Conn) HartResetAndHalt(i int) {
	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolAckhavereset|
		1<<dtm.DmcontrolDmactive)

	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolSetresethaltreq|
		1<<dtm.DmcontrolDmactive)

	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolHartreset|
		1<<dtm.DmcontrolDmactive)

	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolDmactive)

	for c.dtm.Read(dtm.Dmstatus)>>dtm.DmstatusAllhalted&1 == 0 {
	}
}

func (c *Conn) HartResumeAndWaitForHalt(i int) {
	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolResumereq|
		1<<dtm.DmcontrolDmactive)

	for c.dtm.Read(dtm.Dmstatus)>>dtm.DmstatusAllresumeack&1 == 0 {
	}

	for c.dtm.Read(dtm.Dmstatus)>>dtm.DmstatusAllhalted&1 == 0 {
	}
}

func (c *Conn) HartHalt(i int) {
	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolHaltreq|
		1<<dtm.DmcontrolDmactive)

	c.dtm.Write(dtm.Dmcontrol, i<<dtm.DmcontrolHartsello|
		1<<dtm.DmcontrolDmactive)

	for c.dtm.Read(dtm.Dmstatus)>>dtm.DmstatusAllhalted&1 == 0 {
	}
}

func (c *Conn) checkAndWaitCommand() {
	a := c.dtm.Read(dtm.Abstractcs)
	for ; a>>dtm.AbstractcsBusy&1 == 1; a = c.dtm.Read(dtm.Abstractcs) {
	}

	if cmderr := a >> dtm.AbstractcsCmderr & 7; cmderr != dtm.CmderrNone {
		panic(fmt.Errorf("abstract command error: %v", cmderr))
	}
}

func (c *Conn) ReadGPR(i int) int {
	return c.ReadCSR(0x1000 + i)
}

func (c *Conn) ReadCSR(i int) int {
	c.dtm.Write(dtm.Command, dtm.CmdtypeAccessRegister<<dtm.CommandCmdtype|
		2<<dtm.CommandAarsize|
		1<<dtm.CommandTransfer|
		i<<dtm.CommandRegno)

	c.checkAndWaitCommand()
	return c.dtm.Read(dtm.Data0)
}

func (c *Conn) WriteGPR(i, val int) {
	c.WriteCSR(0x1000+i, val)
}

func (c *Conn) WriteCSR(i, val int) {
	c.dtm.Write(dtm.Data0, val)

	c.dtm.Write(dtm.Command, dtm.CmdtypeAccessRegister<<dtm.CommandCmdtype|
		1<<dtm.CommandWrite|
		2<<dtm.CommandAarsize|
		1<<dtm.CommandTransfer|
		i<<dtm.CommandRegno)

	c.checkAndWaitCommand()
}

func (c *Conn) DataRegisterCount() int {
	return c.dtm.Read(dtm.Abstractcs) >> dtm.AbstractcsDatacount & 15
}

func (c *Conn) waitSbcs() int {
	for {
		if val := c.dtm.Read(dtm.Sbcs); val&(1<<dtm.SbcsSbbusy) == 0 {
			if err := val >> dtm.SbcsSberror & 7; err != 0 {
				panic(fmt.Errorf("bus access error: %v", err))
			}

			return val
		}
	}
}

func (c *Conn) ReadMem(addr int, mem []byte) {
	c.dtm.Write(dtm.Sbcs, 2<<dtm.SbcsSbaccess|
		1<<dtm.SbcsSbautoincrement|
		1<<dtm.SbcsSbreadonaddr|
		1<<dtm.SbcsSbreadondata)

	c.dtm.Write(dtm.Sbaddress0, addr&^3)

	for i := -(addr & 3); i < len(mem); i += 4 {
		c.waitSbcs()
		val := c.dtm.Read(dtm.Sbdata0)

		if i >= 0 {
			mem[i] = byte(val)
		}

		if i+1 >= 0 && i+1 < len(mem) {
			mem[i+1] = byte(val >> 8)
		}

		if i+2 >= 0 && i+2 < len(mem) {
			mem[i+2] = byte(val >> 16)
		}

		if i+3 < len(mem) {
			mem[i+3] = byte(val >> 24)
		}
	}
}

func (c *Conn) ReadWord(addr int) int {
	buf := []byte{0, 0, 0, 0}
	c.ReadMem(addr, buf)
	return int(buf[3])<<24 | int(buf[2])<<16 | int(buf[1])<<8 | int(buf[0])
}

func (c *Conn) WriteMem(addr int, mem []byte) {
	c.dtm.Write(dtm.Sbcs, 2<<dtm.SbcsSbaccess|
		1<<dtm.SbcsSbautoincrement)

	c.dtm.Write(dtm.Sbaddress0, addr&^3)

	for i := -(addr & 3); i < len(mem); i += 4 {
		val := 0

		if i >= 0 {
			val = int(mem[i])
		}

		if i+1 >= 0 && i+1 < len(mem) {
			val |= int(mem[i+1]) << 8
		}

		if i+2 >= 0 && i+2 < len(mem) {
			val |= int(mem[i+2]) << 16
		}

		if i+3 < len(mem) {
			val |= int(mem[i+3]) << 24
		}

		c.dtm.Write(dtm.Sbdata0, val)
		c.waitSbcs()
	}
}

func (c *Conn) WriteWord(addr, val int) {
	buf := []byte{byte(val), byte(val >> 8), byte(val >> 16), byte(val >> 24)}
	c.WriteMem(addr, buf)
}
