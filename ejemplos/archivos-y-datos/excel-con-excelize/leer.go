package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	f.SetSheetRow("Sheet1", "A1", &[]any{"Ana", 18})
	f.SetSheetRow("Sheet1", "A2", &[]any{"Beto", 15})
	f.SaveAs("notas.xlsx")
	f.Close()

	f, err := excelize.OpenFile("notas.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	filas, err := f.GetRows("Sheet1")
	fmt.Println(filas, err)
}
