// file: pic18f46q71_comms_5.go
// Service functions for the communications MCU, which is a node on the RS485 bus.
// This particular node is a power & comms distribution board.
//
// Peter J.
// 2026-12-29: Adapted from pic18f26q71_comms_4.go package.
// 2026-12-30: Implement convenience functions.
//

package pic18f46q71_comms_5

import (
	"bufio"
	"bytes"
	"fmt"
	"go.bug.st/serial"
	edaqs "example.com/edaqs"
	_ "strconv"
)

type COMMS_5_MCU struct {
	edaqs.RS485Node
}

func NewCOMMS_5_MCU(sp *serial.Port, id byte) *COMMS_5_MCU {
	return &COMMS_5_MCU{
		Port: sp,
		Id: id,
		BufferedReader: bufio.NewReader(*sp),
	}
}

// Sends the text of a command to the COMMS MCU.
// Returns the text of the RS485 return message.
//
// Each command to the COMMS MCU is encoded as the first character
// of the command text. Any required data follows that character.
//
// The return message should start with the same command character
// and may have more text following that character.
// A command that is not successful should send back a message
// with the word "error" in it, together with some more information.
func (node *COMMS_5_MCU) Command_COMMS_MCU(btext []byte) (resp []byte, err error) {
	cmdByte := btext[0]
	_, err = node.SendMessage(btext)
	if err != nil {
		err = fmt.Errorf("error sending message: %w", err)
		return
	}
	resp, _, err = node.FetchResponse()
	if err != nil {
		err = fmt.Errorf("error fetching response: %w", err)
		return
	}
	if bytes.Contains(resp, []byte("error")) {
		err = fmt.Errorf("response contains error message: %s", string(resp))
		return
	}
	resp = bytes.Trim(resp, " ")
	if resp[0] != cmdByte {
		err = fmt.Errorf("response string did not start with command byte: %s", string(resp))
		return
	}
	resp = bytes.Trim(resp[1:], " ")
	return
}

func (node *COMMS_5_MCU) GetVersion() (resp []byte, err error) {
	resp, err = node.Command_COMMS_MCU([]byte("v"))
	return
}

func (node *COMMS_5_MCU) AssertEventLineLow() (err error) {
	_, err = node.Command_COMMS_MCU([]byte("t"))
	return
}

func (node *COMMS_5_MCU) ReleaseEventLine() (err error) {
	_, err = node.Command_COMMS_MCU([]byte("z"))
	return
}

func (node *COMMS_5_MCU) Check_EventHasPassed() (passed bool, err error) {
	var resp []byte
	resp, err = node.Command_COMMS_MCU([]byte("Q"))
	if err != nil {
		return
	}
	var ievent int
	_, err = fmt.Sscanf(string(resp), "%d", &ievent)
	passed = ievent == 0
	return
}

// Use the PIC's ADC to sense voltage levels.
// Input:
// analog channel selector:
//   0=ANA0 (CURRENT_SENSE)
//   1=ANA1 (V_OFFSET)
//   3=ANA3 (V_OFFSET)
//   4=ANA4 (VBATT_SENSE)
//   5=ANA5 (V5_SENSE)
//   8=ANB0 (VOUT_SENSE_1)
//   9=ANB1 (VOUT_SENSE_2)
//  10=ANB2 (VOUT_SENSE_3)
//  12=ANB4 (VOUT_SENSE_4)
//  13=ANB5 (VOUT_SENSE_5)
// Returns:
//   millivolts/2 as an integer
//
// We have a 4096mV reference and we are using a 12-bit differential converter,
// so the integer count unit is 2 millivolts.
func (node *COMMS_5_MCU) AnalogRead(pin int) (count int, err error) {
	var resp []byte
	wholeCmd := fmt.Sprintf("a %d", pin);
	resp, err = node.Command_COMMS_MCU([]byte(wholeCmd))
	if err != nil {
		return
	}
	_, err = fmt.Sscanf(string(resp), "%d", &count)
	return
}

func (node *COMMS_5_MCU) EnablePort(port_number int) (err error) {
	if port_number >= 1 && port_number <= 5 {
		wholeCmd := fmt.Sprintf("p %d 1", port_number)
		_, err = node.Command_COMMS_MCU([]byte(wholeCmd))
	} else {
		err = fmt.Errorf("invalid port number: %d", port_number);
	}
	return
}

func (node *COMMS_5_MCU) EnablePorts(port_list []int) (err error) {
	for _, port := range(port_list) {
		err = node.EnablePort(port)
		if err != nil {
			fmt.Printf("trying to enable port %d, error is %s", port, err)
		}
	}
	return
}

func (node *COMMS_5_MCU) DisablePort(port_number int) (err error) {
	if port_number >= 1 && port_number <= 5 {
		wholeCmd := fmt.Sprintf("p %d 0", port_number)
		_, err = node.Command_COMMS_MCU([]byte(wholeCmd))
	} else {
		err = fmt.Errorf("invalid port number: %d", port_number);
	}
	return
}

func (node *COMMS_5_MCU) DisablePorts(port_list []int) (err error) {
	for _, port := range(port_list) {
		err = node.DisablePort(port)
		if err != nil {
			fmt.Printf("trying to disable port %d, error is %s", port, err)
		}
	}
	return
}

func (node *COMMS_5_MCU) DisableAllPorts() (err error) {
	for _, port := range([]int{1,2,3,4,5}) {
		err = node.DisablePort(port)
		if err != nil {
			fmt.Printf("trying to disable port %d, error is %s", port, err)
		}
	}
	return
}

// Return integers for FAULTn flags.  1=ok, 0=fault
func (node *COMMS_5_MCU) GetFaultFlags() (ff [5]int, err error) {
	var resp []byte
	resp, err = node.Command_COMMS_MCU([]byte("q"))
	if err == nil {
		_, err = fmt.Sscanf(string(resp), "%d %d %d %d %d",
			                &ff[0], &ff[1], &ff[2], &ff[3], &ff[4])
	}
	return
}

func (node *COMMS_5_MCU) GetVOUT_millivolts(port_number int) (mV int, err error) {
	if port_number >= 1 && port_number <= 5 {
		wholeCmd := fmt.Sprintf("o %d", port_number)
		var resp []byte
		resp, err = node.Command_COMMS_MCU([]byte(wholeCmd))
		if err == nil {
			_, err = fmt.Sscanf(string(resp), "%d", &mV)
		}
	} else {
		err = fmt.Errorf("invalid port number: %d", port_number);
	}
	return
}

func (node *COMMS_5_MCU) GetVBATT_millivolts() (vbatt_mV int, v5v_mV int, err error) {
	var resp []byte
	resp, err = node.Command_COMMS_MCU([]byte("h"))
	if err == nil {
		_, err = fmt.Sscanf(string(resp), "%d %d", &vbatt_mV, &v5v_mV)
	}
	return
}

func (node *COMMS_5_MCU) GetCurrent_milliamps() (mA int, err error) {
	var resp []byte
	resp, err = node.Command_COMMS_MCU([]byte("j"))
	if err == nil {
		_, err = fmt.Sscanf(string(resp), "%d", &mA)
	}
	return
}
