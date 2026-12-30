// Print an editable Android recording. Replace the package with one on the device.
package main

import (
	"fmt"
	"log"

	mockarty "github.com/mockarty/go-sdk"
)

func main() {
	ui := mockarty.NewUITest("Read next article").Platform("android").AppID("org.example.reader").
		Swipe(540, 1800, 540, 600, 350).Scroll("down")
	body, err := ui.ToJSON()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(body))
}
