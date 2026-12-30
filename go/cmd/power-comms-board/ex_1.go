// ex_1.go
// Basic interactions with the PIC18F46Q71 COMMS-5 MCU
// (a.k.a. Power & Comms board).
//
// Peter J. 2026-12-29 Adapted from ads131m04 example.

package main

import (
	"fmt"
	"log"
	comms5 "example.com/edaqs/pic18f46q71_comms_5"
	"time"
)

func ex_1_simple_interaction(pwr_mcu *comms5.COMMS_5_MCU) {
	fmt.Println("Begin Test 1 Simple Interaction...")
	responseBytes, err := pwr_mcu.GetVersion()
	if err != nil {
		log.Printf("error getting version from COMMS_MCU: %v\n", err)
	} else {
		fmt.Printf("COMMS_MCU version string: %v\n", string(responseBytes))
	}
	//
	if eventFlag, err := pwr_mcu.Check_EventHasPassed(); err == nil {
		if eventFlag {
			fmt.Println("Event signal is asserted low.")
		} else {
			fmt.Println("Event signal is not asserted.")
		}
	} else {
		log.Println("Failed to read Event flag.")
	}
	//
	vbatt, v5v, _ := pwr_mcu.GetVBATT_millivolts()
	log.Printf("v_battery= %d mV, v5v_rail= %d mV\n", vbatt, v5v)
	_ = pwr_mcu.EnablePorts([]int{3,4,5})
	time.Sleep(1 * time.Second)
	failFlags, _ := pwr_mcu.GetFaultFlags()
	mV, _ := pwr_mcu.GetVOUT_millivolts(4)
	mA, _ := pwr_mcu.GetCurrent_milliamps()
	log.Printf("After enable, VOUT4=%d mV, current=%d mA, flags=%v\n", mV, mA, failFlags)
	time.Sleep(1 * time.Second)
	_ = pwr_mcu.DisableAllPorts()
	time.Sleep(1 * time.Second)
	failFlags, _ = pwr_mcu.GetFaultFlags()
	mV, _ = pwr_mcu.GetVOUT_millivolts(4);
	mA, _ = pwr_mcu.GetCurrent_milliamps()
	log.Printf("After disable, VOUT4=%d mV, current=%d mA, flags=%v\n", mV, mA, failFlags)
}
