// grafico.go — deterministic SVG chart from the demo hubs.
package main

import "fmt"

func ChartSVG() string {
	d := Demo()
	height := 80 + len(d.Items)*44
	rows := ""
	for i, it := range d.Items {
		y := 56 + i*44
		w := int(it.Score * 5.4)
		rows += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#f5f0e8\" font-family=\"sans-serif\" font-size=\"14\">%s</text><rect x=\"24\" y=\"%d\" width=\"540\" height=\"12\" rx=\"6\" fill=\"#ffffff22\"/><rect x=\"24\" y=\"%d\" width=\"%d\" height=\"12\" rx=\"6\" fill=\"#ff7a66\"/><text x=\"580\" y=\"%d\" fill=\"#ff7a66\" font-family=\"sans-serif\" font-size=\"14\">%.1f</text>\n",
			y+16, it.Name, y+22, y+22, w, y+34, it.Score)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 640 %d\"><rect width=\"640\" height=\"%d\" fill=\"#1a0705\"/><text x=\"24\" y=\"36\" fill=\"#ff7a66\" font-family=\"sans-serif\" font-size=\"20\" font-weight=\"bold\">ARA 1328 · connection hubs</text>\n%s</svg>\n", height, height, rows)
}
