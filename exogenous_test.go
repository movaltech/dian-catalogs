package catalogs

import "testing"

// TestExogenousFormats checks the version of each format by tax year (Resolución 000227 de
// 2025 and its modifications): 1001 and 1005 change in 2026, 2276 in 2027.
func TestExogenousFormats(t *testing.T) {
	for _, c := range []struct {
		format  string
		year    int
		version int
	}{
		{"1001", 2025, 10}, {"1001", 2026, 11}, {"1001", 2027, 11},
		{"1003", 2026, 7}, {"1005", 2025, 8}, {"1005", 2026, 9}, {"1006", 2026, 8},
		{"1007", 2026, 9}, {"1008", 2026, 7}, {"1009", 2026, 7},
		{"2276", 2026, 4}, {"2276", 2027, 5},
	} {
		e, ok := ExogenousFormat(c.format, c.year)
		if !ok || e.Version != c.version {
			t.Errorf("format %s for %d = v%d (%v), want v%d", c.format, c.year, e.Version, ok, c.version)
		}
	}
	if _, ok := ExogenousFormat("1001", 2024); ok {
		t.Error("a version of 1001 for 2024, which the catalog does not cover")
	}
}

// TestExogenousConcepts checks the concepts of each format, and the ones that apply from a
// later tax year.
func TestExogenousConcepts(t *testing.T) {
	count := map[string]int{}
	for _, e := range All(ExogenousConcepts) {
		count[e.Type]++
		if e.Name == "" || e.Description == "" || e.Source == "" {
			t.Errorf("concept %s lacks its text or source", e.Code)
		}
	}
	for format, n := range map[string]int{"1001": 85, "1003": 15, "1007": 20, "1008": 4, "1009": 15} {
		if count[format] != n {
			t.Errorf("format %s: %d concepts, want %d", format, count[format], n)
		}
	}
	for _, c := range []struct {
		code, format, name string
	}{
		{"5002", "1001", "Honorarios"}, {"5016", "1001", "Los demás costos y deducciones"},
		{"1301", "1003", "Retención por salarios prestaciones y demás pagos laborales"},
		{"4001", "1007", "Ingresos brutos de actividades ordinarias"},
		{"1315", "1008", "El valor total del saldo de las cuentas por cobrar a clientes"},
		{"2201", "1009", "El valor del saldo de los pasivos con proveedores"},
	} {
		if e, ok := Get(ExogenousConcepts, c.code); !ok || e.Type != c.format || e.Name != c.name {
			t.Errorf("concept %s = %+v, want %s %q", c.code, e, c.format, c.name)
		}
	}
	gmf, _ := Get(ExogenousConcepts, "5101")
	if gmf.InForce("2025-12-31") || !gmf.InForce("2026-01-01") {
		t.Errorf("5101 (GMF) applies from 2026: %+v", gmf)
	}
	science, _ := Get(ExogenousConcepts, "5106")
	if science.InForce("2026-12-31") || !science.InForce("2027-01-01") {
		t.Errorf("5106 applies from 2027: %+v", science)
	}
}

// TestExogenousThresholds checks the amounts in UVT.
func TestExogenousThresholds(t *testing.T) {
	for code, uvt := range map[string]int{"obligation-gross_income": 2400, "minor_amounts-1001": 3, "minor_amounts-1008": 12, "minor_amounts-1009": 12, "minor_amounts-1007": 0} {
		if e, ok := Get(ExogenousThresholds, code); !ok || e.MinBaseUVT != uvt {
			t.Errorf("%s = %d UVT (%v), want %d", code, e.MinBaseUVT, ok, uvt)
		}
	}
}

// TestExogenousDocumentTypes checks the two tables of art. 1.3.10.1: 43 only in table 1, and
// each format's table.
func TestExogenousDocumentTypes(t *testing.T) {
	if n := len(ExogenousDocumentTypesOf(1)); n != 11 {
		t.Errorf("table 1: %d types, want 11", n)
	}
	two := ExogenousDocumentTypesOf(2)
	if len(two) != 10 {
		t.Errorf("table 2: %d types, want 10", len(two))
	}
	for _, e := range two {
		if e.Code == "43" {
			t.Error("type 43 in table 2")
		}
	}
	if e, _ := Get(ExogenousDocumentTypes, "43"); e.Name != "Sin identificación del exterior o para uso definido por la DIAN" {
		t.Errorf("type 43 = %q", e.Name)
	}
	for format, table := range map[string]int{"1001": 1, "1003": 2, "1007": 1, "1009": 1, "2276": 2} {
		if e, _ := ExogenousFormat(format, 2026); e.DocumentTable != table {
			t.Errorf("format %s: table %d, want %d", format, e.DocumentTable, table)
		}
	}
}

// TestIdentificationTypes checks the invoicing table against the technical annexes: 47 is the
// PEP and 50 the NIT of another country.
func TestIdentificationTypes(t *testing.T) {
	for code, name := range map[string]string{"47": "PEP", "48": "PPT", "50": "NIT de otro país", "91": "NUIP"} {
		if e, _ := Get(IdentificationTypes, code); e.Name != name {
			t.Errorf("identification type %s = %q, want %q", code, e.Name, name)
		}
	}
}

// TestExogenousCountries checks the exógena's code of the countries, which is not their ISO code:
// every country of Countries has one.
func TestExogenousCountries(t *testing.T) {
	for iso, want := range map[string]string{"CO": "169", "US": "249", "es": "245", "NL": "573", "KR": "190"} {
		if code, ok := ExogenousCountryOf(iso); !ok || code != want {
			t.Errorf("%s = %q (%v), want %s", iso, code, ok, want)
		}
	}
	for _, c := range All(Countries) {
		if _, ok := ExogenousCountryOf(c.Code); !ok {
			t.Errorf("%s has no exógena code", c.Code)
		}
	}
	if e, ok := Get(ExogenousInformantEntities, "1"); !ok || e.Name != "Informante General" || len(All(ExogenousInformantEntities)) != 8 {
		t.Errorf("informant entities = %+v", All(ExogenousInformantEntities))
	}
}
