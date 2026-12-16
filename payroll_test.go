package catalogs

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

// TestPayrollTablesMatchAnnex checks the electronic payroll annex's tables 5.5.1 to 5.5.8 by
// their size and a code of each.
func TestPayrollTablesMatchAnnex(t *testing.T) {
	for _, c := range []struct {
		id, code, name string
		rows           int
	}{
		{PayrollPeriods, "4", "Quincenal", 6},
		{ContractTypes, "2", "Término Indefinido", 5},
		{WorkerTypes, "01", "Dependiente", 16},
		{WorkerSubtypes, "00", "No Aplica", 2},
		{OvertimeTypes, "5", "Hora Recargo Diurno Dominical y Festivos", 7},
		{DisabilityTypes, "1", "Común", 3},
		{PayrollXMLTypes, "103", "NominaIndividualDeAjuste", 2},
		{PayrollNoteTypes, "2", "Eliminar", 2},
	} {
		if n := len(All(c.id)); n != c.rows {
			t.Errorf("%s: %d rows, want %d", c.id, n, c.rows)
		}
		if e, _ := Get(c.id, c.code); e.Name != c.name {
			t.Errorf("%s %s: name %q, want %q", c.id, c.code, e.Name, c.name)
		}
	}
	if e, _ := Get(OvertimeTypes, "5"); e.Concept != "HRDDF" || e.RateBp != 7500 {
		t.Errorf("overtime type 5 = %+v, want HRDDF at 7500", e)
	}
}

// TestPeriodsInForce checks that each concept of the catalogs kept by period has exactly one
// row in force on every day from 2023 to 2028.
func TestPeriodsInForce(t *testing.T) {
	concepts := map[string][]string{
		OvertimeRates: {"1", "2", "3", "4", "5", "6", "7"},
		WorkingTime:   {"weekly_hours", "night_start", "night_end"},
		LaborIndemnity: {"threshold_smmlv", "indefinite_low_first_year", "indefinite_low_each_year",
			"indefinite_high_first_year", "indefinite_high_each_year", "work_minimum_days"},
	}
	for id, want := range concepts {
		for y := 2023; y <= 2028; y++ {
			for m := 1; m <= 12; m++ {
				for d := 1; d <= 28; d++ {
					date := fmt.Sprintf("%d-%02d-%02d", y, m, d)
					seen := map[string]int{}
					for _, e := range On(id, date) {
						seen[e.Concept]++
					}
					for _, c := range want {
						if seen[c] != 1 {
							t.Fatalf("%s %s on %s: %d rows in force", id, c, date, seen[c])
						}
					}
				}
			}
		}
	}
}

func TestOvertimeRatesFollowLey2466(t *testing.T) {
	rate := func(code, date string) int {
		for _, e := range On(OvertimeRates, date) {
			if e.Concept == code {
				return e.RateBp
			}
		}
		return -1
	}
	for _, c := range []struct {
		code, date string
		bp         int
	}{
		{"5", "2025-06-30", 7500}, {"5", "2025-07-01", 8000}, {"5", "2026-07-01", 9000}, {"5", "2027-07-01", 10000},
		{"4", "2026-07-01", 11500}, {"6", "2026-07-01", 16500}, {"7", "2026-07-01", 12500}, {"3", "2027-07-01", 3500},
	} {
		if got := rate(c.code, c.date); got != c.bp {
			t.Errorf("overtime %s on %s = %d, want %d", c.code, c.date, got, c.bp)
		}
	}
	hours := func(concept, date string) int {
		for _, e := range On(WorkingTime, date) {
			if e.Concept == concept {
				return e.Hours
			}
		}
		return -1
	}
	if h := hours("weekly_hours", "2026-07-15"); h != 42 {
		t.Errorf("weekly hours on 2026-07-15 = %d, want 42", h)
	}
	if h := hours("night_start", "2025-12-25"); h != 19 {
		t.Errorf("night start on 2025-12-25 = %d, want 19", h)
	}
}

// TestRangesAreContiguous checks that the withholding table and the solidarity fund scales
// leave no gap: each range starts where the one before ends, and only the last is open.
func TestRangesAreContiguous(t *testing.T) {
	w := All(PayrollWithholdingTable)
	for i, e := range w {
		if i > 0 && e.FromUVT != w[i-1].ToUVT {
			t.Errorf("withholding range %s starts at %d, the one before ends at %d", e.Code, e.FromUVT, w[i-1].ToUVT)
		}
		if (e.ToUVT == 0) != (i == len(w)-1) {
			t.Errorf("withholding range %s: only the last is open", e.Code)
		}
	}
	if w[0].FromUVT != 0 || w[0].RateBp != 0 || w[len(w)-1].RateBp != 3900 {
		t.Errorf("withholding table ends = %+v, %+v", w[0], w[len(w)-1])
	}
	f := All(SolidarityFundRates)
	for i, e := range f {
		if i > 0 && e.FromSMMLV != f[i-1].ToSMMLV {
			t.Errorf("solidarity range %s starts at %d, the one before ends at %d", e.Code, e.FromSMMLV, f[i-1].ToSMMLV)
		}
	}
	if f[0].FromSMMLV != 4 || f[0].RateBp != 100 || f[len(f)-1].ToSMMLV != 0 {
		t.Errorf("solidarity scales ends = %+v, %+v", f[0], f[len(f)-1])
	}
}

func TestPayrollValues2026(t *testing.T) {
	if e, _ := Get(TransportAllowance, "2026"); e.ValueCents != 24909500 || e.Year != 2026 {
		t.Errorf("transport allowance 2026 = %+v", e)
	}
	for code, bp := range map[string]int{"health-employee": 400, "health-employer": 850, "pension-employer": 1200, "sena-employer": 200} {
		if e, _ := Get(PayrollContributionRates, code); e.RateBp != bp {
			t.Errorf("%s = %d, want %d", code, e.RateBp, bp)
		}
	}
}

func TestPayrollWithholdingLimits(t *testing.T) {
	if e, _ := Get(PayrollWithholdingLimits, "exempt_income"); e.RateBp != 2500 || e.CapUVT != 790 {
		t.Errorf("exempt_income = %+v", e)
	}
	if e, _ := Get(PayrollWithholdingLimits, "total_relief"); e.RateBp != 4000 || e.CapUVT != 1340 {
		t.Errorf("total_relief = %+v", e)
	}
}

func TestSocialSecurityEntities(t *testing.T) {
	count := map[string]int{}
	for _, e := range All(SocialSecurityEntities) {
		count[e.Type]++
	}
	if count["AFP"] != 8 || count["ARL"] != 10 || count["CCF"] != 42 || count["EPS"] != 27 || count["FCE"] != 1 {
		t.Errorf("entities by type = %v", count)
	}
	for code, name := range map[string]string{"25-14": "AFP COLPENSIONES", "14-23": "ARL POSITIVA", "CCF24": "CCF COMPENSAR", "EPS037": "NUEVA EPS SA."} {
		if e, _ := Get(SocialSecurityEntities, code); e.Name != name {
			t.Errorf("%s = %q, want %q", code, e.Name, name)
		}
	}
	// Every family fund operates in at least one department of the catalog, and only they have
	// departments (the UGPP's list of 14 January 2026).
	for _, e := range All(SocialSecurityEntities) {
		if (e.Type == "CCF") != (len(e.DepartmentCodes) > 0) {
			t.Errorf("%s (%s) departments = %v", e.Code, e.Type, e.DepartmentCodes)
		}
		for _, d := range e.DepartmentCodes {
			if !IsValid(Departments, d) {
				t.Errorf("%s: department %q is not in departments", e.Code, d)
			}
		}
	}
	codes := func(rows []Entry) string {
		var out []string
		for _, e := range rows {
			out = append(out, e.Code)
		}
		return strings.Join(out, ",")
	}
	// The funds that keep severance, by the name the operators' upload file gives them; the
	// pension funds of the State (Colpensiones, Caxdac, Fonprecon) keep none.
	severance := map[string]string{}
	for _, e := range SeveranceFunds() {
		severance[e.Code] = e.SeveranceName
	}
	want := map[string]string{"230201": "PROTECCION", "230301": "PORVENIR", "230901": "SKANDIA", "230904": "SKANDIA", "231001": "COLFONDOS", "899999284": "FNA"}
	if !maps.Equal(severance, want) {
		t.Errorf("severance funds = %v, want %v", severance, want)
	}
	for dept, want := range map[string]string{
		"76": "CCF56,CCF57",                   // Valle del Cauca: Comfenalco Valle and Comfandi
		"11": "CCF21,CCF22,CCF24,CCF26,CCF68", // Bogotá: Cafam, Colsubsidio, Compensar, Comfacundi, Comcaja
		"25": "CCF21,CCF22,CCF24,CCF26,CCF68",
		"68": "CCF38,CCF39,CCF40", // Santander: Cafaba, Cajasan, Comfenalco Santander
		"94": "",                  // Guainía has no fund of its own
	} {
		if got := codes(FamilyFundsIn(dept)); got != want {
			t.Errorf("family funds in %s = %q, want %q", dept, got, want)
		}
	}
}

// TestLaborRiskActivities checks the table of Decreto 768 de 2022: each code is the risk class,
// the CIIU and a two-digit subactivity.
func TestLaborRiskActivities(t *testing.T) {
	rows := All(LaborRiskActivities)
	if len(rows) != 1104 {
		t.Errorf("%d activities, want 1104", len(rows))
	}
	roman := map[byte]string{'1': "I", '2': "II", '3': "III", '4': "IV", '5': "V"}
	for _, e := range rows {
		if len(e.Code) != 7 || roman[e.Code[0]] != e.RiskClass || e.Concept != e.Code[1:5] || e.Name == "" {
			t.Errorf("activity %+v", e)
		}
	}
	if e, ok := Get(LaborRiskActivities, "2016201"); !ok || e.Concept != "0162" {
		t.Errorf("2016201 = %+v", e)
	}
	// Each CIIU's subactivities go 01, 02, 03… in each class.
	subs := map[string]int{}
	for _, e := range rows {
		subs[e.Code[:5]]++
	}
	for _, e := range rows {
		if n := subs[e.Code[:5]]; e.Code[5:] > fmt.Sprintf("%02d", n) {
			t.Errorf("%s: subactivity past the %d of its CIIU", e.Code, n)
		}
	}
	if e, ok := Get(LaborRiskActivities, "3772101"); !ok || e.Concept != "7721" {
		t.Errorf("3772101 = %+v", e)
	}
	for id, code := range map[string]string{PilaContributorTypes: "01", PilaContributorSubtypes: "00", PilaContributorClasses: "B", PilaContributorKinds: "1"} {
		if _, ok := Get(id, code); !ok {
			t.Errorf("%s lacks %s", id, code)
		}
	}
}
