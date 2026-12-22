package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	defer f.Close()
	const h = "Sheet1"

	filas := [][]any{{"Mes", "Total"}, {"Ene", 120}, {"Feb", 95}, {"Mar", 140}}
	for i, fila := range filas {
		celda, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow(h, celda, &fila); err != nil {
			fmt.Println(err)
			return
		}
	}
	f.SetCellValue(h, "A5", "Suma")
	f.SetCellFormula(h, "B5", "SUM(B2:B4)")

	total, err := f.CalcCellValue(h, "B5")
	fmt.Println("total", total, err)
	fmt.Println(f.SaveAs("ventas.xlsx"))
}
