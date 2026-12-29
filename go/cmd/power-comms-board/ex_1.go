// ex_1.go
// Basic interactions with the PIC18F46Q71 COMMS-5 MCU
// (a.k.a. Power & Comms board).
//
// Peter J. 2026-12-29 Adapted from ads131m04 example.

package main

import (
	"fmt"
	"log"
	comms "example.com/edaqs/pic18f46q71_comms_5"
	"time"
)

func ex_1_simple_interaction(comms_mcu *comms.COMMS_5_MCU) {
	fmt.Println("Begin Test 1 Simple Interaction...")
	responseBytes, err := comms_mcu.GetVersion()
	if err != nil {
		log.Printf("error getting version from COMMS_MCU: %v\n", err)
	} else {
		fmt.Printf("COMMS_MCU version string: %v\n", string(responseBytes))
	}
	//
	if eventFlag, err := comms_mcu.Check_EventHasPassed(); err == nil {
		if eventFlag {
			fmt.Println("Event signal is asserted low.")
		} else {
			fmt.Println("Event signal is not asserted.")
		}
	} else {
		log.Println("Failed to read Event flag.")
	}
	//
	_ = comms_mcu.EnablePortPower(4)
	time.Sleep(1 * time.Second)
	mV, _ := comms_mcu.GetVOUT_millivolts(4)
	mA, _ := comms_mcu.GetCurrent_milliamps()
	log.Printf("After enable, VOUT4=%d mV, current=%d mA\n", mV, mA)
	time.Sleep(1 * time.Second)
	_ = comms_mcu.DisablePortPower(4)
	time.Sleep(1 * time.Second)
	mV, _ = comms_mcu.GetVOUT_millivolts(4);
	mA, _ = comms_mcu.GetCurrent_milliamps()
	log.Printf("After disable, VOUT4=%d mV, current=%d mA\n", mV, mA)
}
