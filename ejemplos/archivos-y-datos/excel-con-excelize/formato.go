package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	defer f.Close()
	const h = "Sheet1"
	f.SetSheetRow(h, "A1", &[]any{"Mes", "Total"})
	f.SetSheetRow(h, "A2", &[]any{"Ene", 120.5})
	f.SetSheetRow(h, "A3", &[]any{"Feb", 95})

	negrita, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"3B4CCA"}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	f.SetCellStyle(h, "A1", "B1", negrita)
	f.SetColWidth(h, "A", "B", 14)

	err = f.AddChart(h, "D1", &excelize.Chart{
		Type: excelize.Col,
		Series: []excelize.ChartSeries{{
			Name: "Sheet1!$B$1", Categories: "Sheet1!$A$2:$A$3", Values: "Sheet1!$B$2:$B$3",
		}},
	})
	fmt.Println("gráfico:", err)
	fmt.Println("guardar:", f.SaveAs("ventas.xlsx"))
}
