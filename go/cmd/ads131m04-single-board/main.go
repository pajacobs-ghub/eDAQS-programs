// ads131m04-single-board/main.go
// Drive a single Pico2 + 4xADS131M04 recording board from the command line.
//
// It is intended that the experimenter customize this program
// for the particular set of transducers and experiment activity.
// Once customized, the program runs in the terminal and provides
// an interactive high-level interface to the recording board.
// The first character of every line entered is the command.
// Most commands are just that single character, with some accepting
// and extra argument to help tag the data files.
//
// Peter J. 2027-01-01 Adapted from the ads131m04-16-channel test examples.

package main

import (
	"bufio"
	"flag"
	"fmt"
	"go.bug.st/serial"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	comms "example.com/edaqs/pic18f26q71_comms_4"
	daq "example.com/edaqs/pico2_daq_4x_ads131m04"
)

// Compile-time values.  The user may change these, as needed.
var baud int = 230400
var nodeId string = "K"
var dataDir string = "data"

// Data that is available globally to the service functions.
var comms_mcu *comms.COMMS_4_MCU
var daq_mcu *daq.Pico2_DAQ_MCU


func main() {
	fmt.Println("Drive a single Pico2 + 4xADS131M04 recording board...")
	ports, err := serial.GetPortsList()
	if err != nil {
		log.Fatal(err)
	}
	if len(ports) == 0 {
		log.Fatal("No serial ports found!")
	}
	for _, port := range ports {
		fmt.Printf("  Found port: %v\n", port)
	}
	// These default values may be overridden using command-line flags.
	portName := flag.String("port", "/dev/ttyUSB0", "Name of the serial port")
	timeStr := flag.String("timeout", "40ms", "Timeout, with units")
	flag.Parse()
	fmt.Printf("  Selected serial port: %v\n", *portName)
	fmt.Printf("  When awaiting response, timeout: %v\n", *timeStr)
	fmt.Printf("  Baud rate: %d\n", baud)
	fmt.Printf("  Node Id (single character): %s\n", nodeId)
	//
	mode := &serial.Mode{
		BaudRate: baud,
	}
	port, err := serial.Open(*portName, mode)
	if err != nil {
		log.Fatal("failed to open serial port: ", err)
	}
	timeOut, err := time.ParseDuration(*timeStr)
	if err != nil {
		log.Fatal("failed to parse timeout: ", err)
	}
	err = port.SetReadTimeout(timeOut)
	if err != nil {
		log.Fatal("failed to set timeout: ", err)
	}
	// Use -a single byte for the node identity.
	comms_mcu = comms.NewCOMMS_4_MCU(&port, []byte(nodeId)[0])
	daq_mcu = daq.NewPico2_DAQ_MCU(comms_mcu)
	err = check_version_strings()
	if err != nil {
		log.Fatal("failed to get version strings: ", err)
	}
	//
	fmt.Println("Ready to accept commands.  Control-C to interrupt. 'h' for help")
	reader := bufio.NewReader(os.Stdin)
CommandLoop:
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		command_text := strings.TrimSpace(input)
		// fmt.Printf("Command is: %s\n", command_text)
		if len(command_text) == 0 {
			continue
		}
		var t time.Time
		var fileName, folderPath string
		var tag string
		var words []string
		switch command_text[0] {
		case 'h':
			fmt.Println("Available commands are:")
			fmt.Println("h        Print this help message.")
			fmt.Println("r        Reset the DAQ_MCU.")
			fmt.Println("c        Configure analog channels.")
			fmt.Println("d        Display virtual register values for DAQ_MCU")
			fmt.Println("i <tag>  Make a short recording immediately,")
			fmt.Println("         then fetch data and save.")
			fmt.Println("t <tag>  Start recording, capture transient event,")
			fmt.Println("         then fetch data and save.")
			fmt.Println("f <tag>  Fetch previously-recorded data and save.")
			fmt.Println("q        Quit command loop and program")
		case 'r': reset_DAQ_MCU()
		case 'c': configure_channels()
		case 'd': display_register_values()
		case 'i':
			words = strings.Split(command_text, " ")
			if len(words) > 1 {
				tag = words[1]
			} else {
				tag = "notag"
			}
			t = time.Now()
			fileName = fmt.Sprintf("%s/%d-%02d-%02dT%02d-%02d-%02d-node-%s-%s",
				dataDir,
				t.Year(), t.Month(), t.Day(),
				t.Hour(), t.Minute(), t.Second(),
				nodeId, tag)
			folderPath = filepath.Dir(fileName)
			err = os.MkdirAll(folderPath, os.ModePerm)
			if err != nil {
				log.Fatal("borked on creating data directory")
			}
			record_samples_immediately(fileName)
		case 't':
			words = strings.Split(command_text, " ")
			if len(words) > 1 {
				tag = words[1]
			} else {
				tag = "notag"
			}
			t = time.Now()
			fileName = fmt.Sprintf("%s/%d-%02d-%02dT%02d-%02d-%02d-node-%s-%s",
				dataDir,
				t.Year(), t.Month(), t.Day(),
				t.Hour(), t.Minute(), t.Second(),
				nodeId, tag)
			folderPath = filepath.Dir(fileName)
			err = os.MkdirAll(folderPath, os.ModePerm)
			if err != nil {
				log.Fatal("borked on creating data directory")
			}
			record_transient_event(fileName)
		case 'f':
			words = strings.Split(command_text, " ")
			if len(words) > 1 {
				tag = words[1]
			} else {
				tag = "notag"
			}
			t = time.Now()
			fileName = fmt.Sprintf("%s/%d-%02d-%02dT%02d-%02d-%02d-node-%s-%s",
				dataDir,
				t.Year(), t.Month(), t.Day(),
				t.Hour(), t.Minute(), t.Second(),
				nodeId, tag)
			folderPath = filepath.Dir(fileName)
			err = os.MkdirAll(folderPath, os.ModePerm)
			if err != nil {
				log.Fatal("borked on creating data directory")
			}
			fetch_data_and_save(fileName)
		case 'q':
			break CommandLoop
		default: fmt.Printf("Invalid command: %s\n", command_text)
		}
	}
	fmt.Println("Done.")
} // end func main

//
// Command-service functions follow...
//

func check_version_strings() (err error) {
	var responseBytes []byte
	responseBytes, err = comms_mcu.GetVersion()
	if err != nil {
		err = fmt.Errorf("error getting version from COMMS_MCU: %w\n", err)
		return
	} else {
		fmt.Printf("COMMS_MCU version string: %v\n", string(responseBytes))
	}
	var response2Bytes []byte
	response2Bytes, err = daq_mcu.GetVersion()
	if err != nil {
		fmt.Errorf("error getting version from DAQ_MCU: %w\n", err)
		return
	} else {
		fmt.Printf("DAQ_MCU version string: %v\n", string(response2Bytes))
	}
	return
}

func reset_DAQ_MCU() {
	fmt.Println("Resetting DAQ_MCU (and waiting a couple of seconds).")
	_ = comms_mcu.ReleaseEventLine()
	_ = comms_mcu.Reset_DAQ_MCU()
	time.Sleep(2 * time.Second)
	_ = daq_mcu.SetRegistersToFactoryValues()
	fmt.Println("Done.")
}

func configure_channels() {
	// You will probably want to customize this function
	// to suit your particular experimental set-up.
	fmt.Println("Configure analog channels.")
	_ = daq_mcu.SetNChannels(2)
	_ = daq_mcu.SetPGA(0, 0, daq.X2)
	_ = daq_mcu.SetPGA(0, 1, daq.X2)
	fmt.Println("Done.")
}

func display_register_values() {
	vals, err := daq_mcu.GetAllRegValuesAsString()
	if err != nil {
		log.Printf("error getting vreg values: %v", err)
		return
	}
	fmt.Printf("DAQ_MCU register values: %s\n", vals)
}

func wait_for_event() {
	for {
		fmt.Println("Waiting...")
		time.Sleep(1 * time.Second)
		done, _ := comms_mcu.Check_EventHasPassed()
		if done {
			break
		}
	}
	fmt.Println("Event has passed.")
}

func wait_until_ready() {
	for {
		ready, _ := comms_mcu.Check_DAQ_MCU_Ready()
		if ready {
			break
		}
		time.Sleep(1 * time.Second)
	}
	fmt.Println("DAQ_MCU is ready.")
}

func record_samples_immediately(fileName string) {
	// This function is intended for the calibration phase
	// of the experiment when we would like to collect snapshots
	// of sensor data at known pressures.
	//
	// Feel free to customize this function.
	// You are likely to want to adjust the number of sample sets
	// that are in the recording.
	fmt.Println("Immediately make a short recording.")
	_ = daq_mcu.SetTriggerImmediate()
	_ = daq_mcu.SetNSamples(100)
	//
	err := daq_mcu.StartSampling()
	if err != nil {
		log.Printf("oops, error while starting to sample: %v\n", err)
		return
	}
	wait_for_event()
	wait_until_ready()
	options := daq.FetchOptions{
		PreTrigger: 0,
		TotalSamples: 100,
		Packed: true}
	rec, err := daq_mcu.GetRecordedDataByIndex(&options)
	if err != nil {
		log.Printf("oops: %v\n", err)
	}
	// fmt.Printf("rec = %v\n", rec)
	err = rec.Save(fileName)
	if err != nil {
		log.Printf("oops: %v\n", err)
	}
	avgs, stddevs := rec.Stats()
	if avgs != nil {
		fmt.Printf("Channel:average(stddev)")
		for i, v := range(avgs) {
			fmt.Printf(" %d:%d(%d)", i, int(v), int(stddevs[i]))
			if i < len(avgs)-1 {
				fmt.Printf(",")
			}
		}
		fmt.Printf("\n")
	}
	fmt.Println("Done.")
}

func record_transient_event(fileName string) {
	// This function is intended for the main dat-capture phase
	// of the experiment when we would like to collect a snapshot
	// of sensor data during the tunnel's flow time.
	//
	// Feel free to customize this function.
	// You are likely to want to adjust the trigger parameters
	// to suit the particular signal used to identify the event
	// and, also, the number of samples in the recording.
	// Remember that indexing of the channels starts at zero.
	_ = daq_mcu.SetTriggerInternal(1, 100000, daq.SLOPE_POS)
	_ = daq_mcu.SetNSamples(400)
	//
	fmt.Println("Start sampling and wait for event, then wait until DAQ_MCU is not busy.")
	err := daq_mcu.StartSampling()
	if err != nil {
		log.Printf("oops, error while starting to sample: %v\n", err)
		return
	}
	wait_for_event()
	wait_until_ready()
	options := daq.FetchOptions{
		PreTrigger: 100,
		TotalSamples: 500,
		Packed: false,
		PrintCount: 50}
	rec, err := daq_mcu.GetRecordedDataByIndex(&options)
	if err != nil {
		log.Printf("oops: %v\n", err)
	}
	// fmt.Printf("rec = %v\n", rec)
	err = rec.Save(fileName)
	if err != nil {
		log.Printf("oops: %v\n", err)
	}
	fmt.Println("Done.")
}

func fetch_data_and_save(fileName string) {
	// If you have data previously recorded and still in the DAQ_MCU,
	// this function can be used to fetch and save that data.
	//
	// This may be needed in the situation that a previous fetch-and-save
	// process was interrupted or, maybe, you would like to make a different
	// sample-set selection.
	fmt.Println("Fetch previously-recorded data and save.")
	ready, _ := comms_mcu.Check_DAQ_MCU_Ready()
	if !ready {
		fmt.Println("DAQ_MCU is not ready.  Maybe it is still recording.")
		return
	}
	options := daq.FetchOptions{
		PreTrigger: 100,
		TotalSamples: 500,
		Packed: false,
		PrintCount: 50}
	rec, err := daq_mcu.GetRecordedDataByIndex(&options)
	if err != nil {
		log.Printf("oops: %v\n", err)
	}
	err = rec.Save(fileName)
	if err != nil {
		log.Printf("oops: %v\n", err)
	}
	fmt.Println("Done.")
}

