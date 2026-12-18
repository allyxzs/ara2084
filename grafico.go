
package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders a deterministic bar chart of demo risk scores.
func ChartSVG() string {
	s, _ := Assess(DemoScenarios())
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 470\" width=\"900\" height=\"470\">\n")
	b.WriteString("<rect width=\"900\" height=\"470\" fill=\"#141003\"/>\n")
	// stratosphere veil bands
	b.WriteString("<rect x=\"0\" y=\"60\" width=\"900\" height=\"34\" fill=\"#facc15\" opacity=\"0.35\"/>\n")
	b.WriteString("<rect x=\"0\" y=\"100\" width=\"900\" height=\"22\" fill=\"#38bdf8\" opacity=\"0.3\"/>\n")
	b.WriteString("<text x=\"40\" y=\"48\" fill=\"#f8fafc\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"bold\">ARA 2084 — risk score by scenario (demo)</text>\n")
	for i, it := range s.Items {
		y := 150 + i*62
		w := int(it.Score * 5.2)
		if w < 4 {
			w = 4
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" fill=\"#e2e8f0\" font-family=\"sans-serif\" font-size=\"16\">%s</text>\n", y+18, it.Name)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"%d\" height=\"16\" rx=\"8\" fill=\"#facc15\"/>\n", y+26, w)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=\"#fde68a\" font-family=\"sans-serif\" font-size=\"16\" font-weight=\"bold\">%.1f %s · %.2f K</text>\n", 56+w, y+40, it.Score, it.Grade, it.Cooling)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
