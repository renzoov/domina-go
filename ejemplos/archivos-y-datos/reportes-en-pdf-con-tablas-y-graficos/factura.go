package main

import (
	"fmt"

	"github.com/go-pdf/fpdf"
)

func main() {
	pdf := fpdf.New("P", "mm", "A4", "")
	es := pdf.UnicodeTranslatorFromDescriptor("") // tildes y ñ
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 20)
	pdf.CellFormat(0, 12, es("Factura n.º 128"), "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "", 12)
	pdf.SetFillColor(230, 233, 255)
	filas := [][]string{{"Producto", "Precio"}, {"Pan", "2.50"}, {"Té de limón", "5.00"}}
	for i, f := range filas {
		pdf.CellFormat(100, 9, es(f[0]), "1", 0, "L", i == 0, 0, "")
		pdf.CellFormat(40, 9, f[1], "1", 1, "R", i == 0, 0, "")
	}
	fmt.Println("páginas:", pdf.PageCount())
	fmt.Println("guardar:", pdf.OutputFileAndClose("factura.pdf"))
}
