package main

import (
	"fmt"
	"slices"

	"github.com/go-pdf/fpdf"
)

func main() {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 11)

	ventas := []float64{120, 95, 140}
	meses := []string{"Ene", "Feb", "Mar"}
	mayor, base := slices.Max(ventas), 100.0
	pdf.SetFillColor(59, 76, 202)
	for i, v := range ventas {
		alto := v / mayor * 60
		x := 20 + float64(i)*30
		pdf.Rect(x, base-alto, 20, alto, "F")
		pdf.Text(x+5, base+6, meses[i])
	}
	fmt.Println(pdf.OutputFileAndClose("grafico.pdf"))
}
