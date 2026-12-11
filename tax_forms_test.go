package catalogs

import (
	"regexp"
	"strconv"
	"testing"
)

// TestTaxForm350 checks the form 350 of 2026: casillas 29 to 138 once each, their pairs of base
// and withholding, and the totals' formulas as the instructions give them.
func TestTaxForm350(t *testing.T) {
	lines := TaxForm("350", "2026-07-01")
	if len(lines) != 110 {
		t.Fatalf("form 350 has %d casillas, want 110", len(lines))
	}
	byLine := map[int]Entry{}
	for i, e := range lines {
		if e.Line != 29+i {
			t.Fatalf("casilla %d where %d was expected", e.Line, 29+i)
		}
		if e.Name == "" || e.Type == "" || e.Section == "" || e.Source == "" {
			t.Errorf("casilla %d lacks its name, type, section or source", e.Line)
		}
		byLine[e.Line] = e
	}
	for _, c := range []struct {
		line          int
		name, typ, to string
	}{
		{77, "Rentas de trabajo", "base", "NATURAL"}, {93, "Rentas de trabajo", "withholding", "NATURAL"},
		{29, "Honorarios", "base", "JURIDICA"}, {42, "Honorarios", "withholding", "JURIDICA"},
		{36, "Compras", "base", "JURIDICA"}, {102, "Compras", "withholding", "NATURAL"},
		{60, "Ventas", "base", "JURIDICA"}, {121, "Ventas", "withholding", "NATURAL"},
		{131, "A responsables del impuesto sobre las ventas", "withholding", ""},
	} {
		e := byLine[c.line]
		if e.Name != c.name || e.Type != c.typ || e.Payee != c.to {
			t.Errorf("casilla %d = %q %s %s, want %q %s %s", c.line, e.Name, e.Type, e.Payee, c.name, c.typ, c.to)
		}
	}
	// Every total adds casillas that exist, and 130 adds every withholding of the income tax.
	term := regexp.MustCompile(`([+-])(\d+)`)
	for _, e := range lines {
		if e.Type != "total" {
			continue
		}
		for _, m := range term.FindAllStringSubmatch(e.Formula, -1) {
			n, _ := strconv.Atoi(m[2])
			if _, ok := byLine[n]; !ok || n >= e.Line {
				t.Errorf("total %d uses casilla %d", e.Line, n)
			}
		}
	}
	renta := 0
	for _, e := range lines {
		if e.Type == "withholding" && e.Section != "iva" && e.Section != "timbre" {
			renta++
		}
	}
	if got := len(term.FindAllString(byLine[130].Formula, -1)); got != renta+1 {
		t.Errorf("casilla 130 has %d terms, want the %d withholdings and 129", got, renta)
	}
	if byLine[138].Formula != "+136+137" || byLine[134].Formula != "+131+132-133" {
		t.Errorf("totals 134 and 138 = %q, %q", byLine[134].Formula, byLine[138].Formula)
	}
	if len(TaxForm("350", "2025-12-31")) != 0 {
		t.Error("the 2026 form applies to 2025, which the catalog does not cover")
	}
}

// TestTaxForm220 checks the certificate's casillas 36 to 60, each with the columns of format
// 2276 it adds, and casilla 52 adding 36 to 51.
func TestTaxForm220(t *testing.T) {
	lines := TaxForm("220", "2025-12-31")
	if len(lines) != 25 || lines[0].Line != 36 || lines[24].Line != 60 {
		t.Fatalf("form 220 = %d casillas", len(lines))
	}
	for _, e := range lines {
		if e.Line == 52 {
			if e.Type != "total" || e.Formula != "+36+37+38+39+40+41+42+43+44+45+46+47+48+49+50+51" {
				t.Errorf("casilla 52 = %s %q", e.Type, e.Formula)
			}
			continue
		}
		if len(e.Sources) == 0 {
			t.Errorf("casilla %d adds no column of the 2276", e.Line)
		}
	}
	if lines[24].Sources[0] != "vare" || lines[3].Sources[1] != "paec" {
		t.Errorf("casilla 60 = %v, 39 = %v", lines[24].Sources, lines[3].Sources)
	}
}
