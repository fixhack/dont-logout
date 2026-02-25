package main

import (
	"fmt"
	"strconv"

	"github.com/go-vgo/robotgo"
)

func move() {
	fmt.Printf("Initiating the \"DONT CLOSE MY REMOTE DESKTOP SESSION\"\n")
	// name, err := robotgo.FindName(21540)
	// if err != nil {
	// 	fmt.Printf("Error: %v", err)
	// }
	// fmt.Printf("Program Name: %s", name)

	fpid, err := robotgo.FindIds("mstsc.exe")
	if err != nil {
		fmt.Printf("Error: Process msts.exe Not Found %v", err)
		return
	}
	fmt.Printf("Process id of msts.exe: %d", fpid[0])

	robotgo.KeySleep = 200
	// robotgo.KeyTap(robotgo.Cmd, robotgo.KeyR)
	robotgo.Sleep(20)

	var i int64
	for i = 0; i < 10000; i++ {
		robotgo.Sleep(2)
		robotgo.KeyTap(robotgo.KeyE, fpid[0])
		robotgo.KeyTap(robotgo.KeyC, fpid[0])
		robotgo.KeyTap(robotgo.KeyH, fpid[0])
		robotgo.KeyTap(robotgo.KeyO, fpid[0])
		robotgo.KeyTap(robotgo.Space, fpid[0])
		robotgo.KeyTap("\"", fpid[0])
		robotgo.KeyTap(robotgo.KeyH, fpid[0])
		robotgo.KeyTap(robotgo.KeyE, fpid[0])
		robotgo.KeyTap(robotgo.KeyL, fpid[0])
		robotgo.KeyTap(robotgo.KeyL, fpid[0])
		robotgo.KeyTap(robotgo.KeyO, fpid[0])
		robotgo.KeyTap(robotgo.Space, fpid[0])
		robotgo.KeyTap(robotgo.KeyW, fpid[0])
		robotgo.KeyTap(robotgo.KeyO, fpid[0])
		robotgo.KeyTap(robotgo.KeyR, fpid[0])
		robotgo.KeyTap(robotgo.KeyL, fpid[0])
		robotgo.KeyTap(robotgo.KeyD, fpid[0])
		robotgo.KeyTap(robotgo.Space, fpid[0])

		//		robotgo.KeyTap(robotgo.Enter, fpid[0])
	}

}

func move2() {
	fmt.Printf("Initiating the \"DONT LOGOUT\"\n")

	// for i := 0; i < 10000; i++ {
	// 	robotgo.MoveSmooth(100, 200)
	// 	robotgo.MoveSmooth(300, 600)
	// 	robotgo.MoveSmooth(600, 200)

	// 	fmt.Printf("Iteration %d\n", i)
	// }

	robotgo.KeySleep = 200
	// robotgo.KeyTap(robotgo.Cmd, robotgo.KeyR)
	robotgo.Sleep(20)
	// robotgo.KeyTap(robotgo.KeyC)
	// robotgo.KeyTap(robotgo.KeyM)
	// robotgo.KeyTap(robotgo.KeyD)
	// robotgo.KeyTap(".")
	// robotgo.KeyTap(robotgo.KeyE)
	// robotgo.KeyTap(robotgo.KeyX)
	// robotgo.KeyTap(robotgo.KeyE)
	// robotgo.KeyTap(robotgo.Enter)
	var i int64
	for i = 0; i < 10000; i++ {
		robotgo.Sleep(10)
		robotgo.KeyTap(robotgo.KeyE)
		robotgo.KeyTap(robotgo.KeyC)
		robotgo.KeyTap(robotgo.KeyH)
		robotgo.KeyTap(robotgo.KeyO)
		robotgo.KeyTap(robotgo.Space)
		robotgo.KeyTap("\"")
		robotgo.KeyTap(robotgo.KeyH)
		robotgo.KeyTap(robotgo.KeyE)
		robotgo.KeyTap(robotgo.KeyL)
		robotgo.KeyTap(robotgo.KeyL)
		robotgo.KeyTap(robotgo.KeyO)
		robotgo.KeyTap(robotgo.Space)
		robotgo.KeyTap(robotgo.KeyW)
		robotgo.KeyTap(robotgo.KeyO)
		robotgo.KeyTap(robotgo.KeyR)
		robotgo.KeyTap(robotgo.KeyL)
		robotgo.KeyTap(robotgo.KeyD)
		robotgo.KeyTap(robotgo.Space)
		robotgo.KeyTap(fmt.Sprintf("%4v", strconv.FormatInt(i, 10)))
		robotgo.KeyTap("\"")
		// robotgo.KeyTap("echo \"Hello World \"")
		// robotgo.KeyTap(robotgo.Enter)
	}
}

func main() {
	move2()
}
