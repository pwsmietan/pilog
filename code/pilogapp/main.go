/*
Abstract: Daniel (TBD) and Paul (NT7PS) have written a lightweight QSO logger
targetted at the Raspberry Pi platform. The objective was to develop a simple
to use logger that can be used anywhere and resolve US FCC callsigns.
*/
package main

import (
	"fmt"
	"pilogapp/pkgs/crud"
)

func main() {
	message := crud.Show("NT7PS")
	fmt.Println(message)
}
