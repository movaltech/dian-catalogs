package catalogs

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"
)

func TestIndexMatchesEmbeddedFiles(t *testing.T) {
	raw, err := embeddedFS.ReadFile("index.json")
	if err != nil {
		t.Fatalf("reading index.json: %v", err)
	}

	var idx indexFile
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatalf("parsing index.json: %v", err)
	}

	if len(idx.Catalogs) == 0 {
		t.Fatal("index.json declares no catalogs")
	}

	for _, c := range idx.Catalogs {
		entries := All(c.ID)
		if entries == nil {
			t.Errorf("catalog %q: not loaded", c.ID)
			continue
		}
		if len(entries) != c.Rows {
			t.Errorf("catalog %q: index.json says %d rows, loaded %d", c.ID, c.Rows, len(entries))
		}
	}
}

func TestCatalogIDsMatchesIndex(t *testing.T) {
	ids := CatalogIDs()
	if len(ids) != 61 {
		t.Fatalf("expected 61 catalogs, got %d: %v", len(ids), ids)
	}
}

func TestGetKnownEntry(t *testing.T) {
	entry, ok := Get(Departments, "05")
	if !ok {
		t.Fatal("expected department 05 to exist")
	}
	if entry.Name != "Antioquia" {
		t.Fatalf("expected Antioquia, got %q", entry.Name)
	}
}

// TestGetCurrencyHasSymbol and TestGetItemStandardHasAgencyID guard the two catalogs whose
// shape doesn't fit plain {code, name, description}: Currencies carries Symbol instead of
// Description, and ItemStandards carries AgencyID alongside it. A field present in the JSON
// but missing from Entry fails silently (encoding/json just drops it, no compile error, no
// panic) -- these exist so that regression is caught here instead of downstream, the way
// item_standards' agency_id already caused a real DIAN rejection (FAZ12) in a consumer that
// once hardcoded this exact lookup.
func TestGetCurrencyHasSymbol(t *testing.T) {
	entry, ok := Get(Currencies, "COP")
	if !ok {
		t.Fatal("expected currency COP to exist")
	}
	if entry.Symbol != "$" {
		t.Fatalf("expected COP symbol %q, got %q", "$", entry.Symbol)
	}
}

func TestGetItemStandardHasAgencyID(t *testing.T) {
	entry, ok := Get(ItemStandards, "001")
	if !ok {
		t.Fatal("expected item standard 001 (UNSPSC) to exist")
	}
	if entry.AgencyID != "10" {
		t.Fatalf("expected UNSPSC agency_id %q, got %q", "10", entry.AgencyID)
	}
}

// TestGetWithholdingConceptHasCompositeCodeAndAccounts guards
// WithholdingConcepts' own shape: a compound code
// ("{concepto}-{JURIDICA|NATURAL|BOTH}") and the accounting-specific
// fields (RateBp, MinBaseUVT, AccountPayable, AccountReceivable,
// ApplicableTo, Type) no other catalog populates.
func TestGetWithholdingConceptHasCompositeCodeAndAccounts(t *testing.T) {
	entry, ok := Get(WithholdingConcepts, "03-NATURAL")
	if !ok {
		t.Fatal("expected withholding concept 03-NATURAL to exist")
	}
	if entry.Type != "RETEFUENTE" || entry.RateBp != 1000 || entry.ApplicableTo != "NATURAL" {
		t.Fatalf("entry = %+v, want Type=RETEFUENTE RateBp=1000 ApplicableTo=NATURAL", entry)
	}
	if entry.AccountPayable != "236515" || entry.AccountReceivable != "135505" {
		t.Fatalf("entry = %+v, want AccountPayable=236515 AccountReceivable=135505", entry)
	}
}

func TestUVT2026(t *testing.T) {
	entry, ok := Get(UVT, "2026")
	if !ok || entry.Year != 2026 || entry.ValueCents != 5237400 {
		t.Fatalf("uvt 2026 = %+v, %v; want 5237400 cents (Resolución DIAN 000238 de 2025)", entry, ok)
	}
}

func TestUVT2027(t *testing.T) {
	entry, ok := Get(UVT, "2027")
	if !ok || entry.Year != 2027 || entry.ValueCents != 5567300 {
		t.Fatalf("uvt 2027 = %+v, %v; want 5567300 cents (Resolución DIAN 000045 de 2026)", entry, ok)
	}
}

func TestARL2027(t *testing.T) {
	for class, bp := range map[string]int{"I": 52, "V": 696} {
		entry, ok := Get(ARLRates, "2027-"+class)
		if !ok || entry.Year != 2027 || entry.RateBp != bp {
			t.Fatalf("arl 2027-%s = %+v, %v; want %d bp", class, entry, ok, bp)
		}
	}
}

func TestGetUVTHasYearAndValue(t *testing.T) {
	entry, ok := Get(UVT, "2025")
	if !ok {
		t.Fatal("expected uvt 2025 to exist")
	}
	if entry.Year != 2025 || entry.ValueCents != 4979900 {
		t.Fatalf("entry = %+v, want Year=2025 ValueCents=4979900", entry)
	}
}

func TestGetARLRateHasCompositeCodeAndRiskClass(t *testing.T) {
	entry, ok := Get(ARLRates, "2025-III")
	if !ok {
		t.Fatal("expected arl_rates 2025-III to exist")
	}
	if entry.Year != 2025 || entry.RiskClass != "III" || entry.RateBp != 244 {
		t.Fatalf("entry = %+v, want Year=2025 RiskClass=III RateBp=244", entry)
	}
}

func TestGetSMMLVHasValue(t *testing.T) {
	entry, ok := Get(SMMLV, "2026")
	if !ok {
		t.Fatal("expected smmlv 2026 to exist")
	}
	if entry.ValueCents != 175090500 {
		t.Fatalf("entry.ValueCents = %d, want 175090500", entry.ValueCents)
	}
}

func TestGetPlasticBagTaxHasValue(t *testing.T) {
	entry, ok := Get(PlasticBagTax, "2026")
	if !ok {
		t.Fatal("expected plastic_bag_tax 2026 to exist")
	}
	if entry.Year != 2026 || entry.ValueCents != 7300 {
		t.Fatalf("entry = %+v, want Year=2026 ValueCents=7300", entry)
	}
}

func TestGetIncomeTaxRateHasRate(t *testing.T) {
	entry, ok := Get(IncomeTaxRates, "2022")
	if !ok {
		t.Fatal("expected income_tax_rates 2022 to exist")
	}
	if entry.RateBp != 3500 {
		t.Fatalf("entry.RateBp = %d, want 3500", entry.RateBp)
	}
}

func TestGetUnknownCatalog(t *testing.T) {
	if _, ok := Get("does_not_exist", "05"); ok {
		t.Fatal("expected unknown catalog to return ok=false")
	}
}

func TestGetUnknownCode(t *testing.T) {
	if _, ok := Get(Departments, "99999"); ok {
		t.Fatal("expected unknown code to return ok=false")
	}
}

func TestIsValid(t *testing.T) {
	if !IsValid(DianTaxTypes, "01") {
		t.Fatal("expected DianTaxTypes 01 (IVA) to be valid")
	}
	if IsValid(DianTaxTypes, "zz") {
		t.Fatal("expected DianTaxTypes zz to be invalid")
	}
}

// DIAN validates cac:TaxScheme/cbc:Name against the "Nombre" column of the tributes table
// (rule DEAS17 of the Documento Equivalente annex V1.0, table 16.5.2).
func TestTaxTypeNamesMatchDianTable(t *testing.T) {
	for code, name := range map[string]string{
		"06": "ReteRenta", "08": "IC Porcentual", "22": "INC Bolsas",
		"30": "IC Datos", "32": "ICL", "33": "INPP", "34": "IBUA", "36": "ADV",
	} {
		if e, ok := Get(DianTaxTypes, code); !ok || e.Name != name {
			t.Errorf("tax type %s = %q (%v), want %q", code, e.Name, ok, name)
		}
	}
}

// Every row of the tables people read by abbreviation has one, and the annex's name stays.
func TestShortNames(t *testing.T) {
	for _, id := range []string{DianTaxTypes, IdentificationTypes, DianDocumentTypes} {
		for _, e := range All(id) {
			if e.Short == "" {
				t.Errorf("%s %s has no short name", id, e.Code)
			}
		}
	}
	for _, c := range []struct{ catalog, code, name, short string }{
		{DianTaxTypes, "06", "ReteRenta", "ReteFuente"},
		{DianTaxTypes, "01", "IVA", "IVA"},
		{IdentificationTypes, "13", "Cédula de Ciudadanía", "CC"},
		{IdentificationTypes, "31", "NIT", "NIT"},
		{DianDocumentTypes, "91", "Nota Crédito", "Nota crédito"},
	} {
		if e, ok := Get(c.catalog, c.code); !ok || e.Name != c.name || e.Short != c.short {
			t.Errorf("%s %s = %q / %q (%v), want %q / %q", c.catalog, c.code, e.Name, e.Short, ok, c.name, c.short)
		}
	}
}

func TestIsValidMunicipality(t *testing.T) {
	if !IsValidMunicipality("05001", "05") {
		t.Fatal("expected Medellín (05001) to belong to Antioquia (05)")
	}
	if IsValidMunicipality("05001", "08") {
		t.Fatal("expected Medellín (05001) to not belong to Atlántico (08)")
	}
	if IsValidMunicipality("99999", "05") {
		t.Fatal("expected unknown municipality code to be invalid")
	}
}

func TestAllSortedByCode(t *testing.T) {
	entries := All(Departments)
	for i := 1; i < len(entries); i++ {
		if entries[i-1].Code >= entries[i].Code {
			t.Fatalf("entries not sorted by code: %q >= %q", entries[i-1].Code, entries[i].Code)
		}
	}
}

// TestNoteConceptsMatchDianTables locks in the codes of DIAN tables 13.2.4 and 13.2.5 and
// two names whose accents DIAN validates literally.
func TestNoteConceptsMatchDianTables(t *testing.T) {
	for catalog, n := range map[string]int{CreditNoteConcepts: 6, DebitNoteConcepts: 4, AdjustmentNoteConcepts: 5, EquivalentDocumentNoteConcepts: 5, AllowanceChargeCodes: 4, TaxRates: 26} {
		if got := len(All(catalog)); got != n {
			t.Errorf("%s has %d entries, want %d", catalog, got, n)
		}
	}
	if e, _ := Get(CreditNoteConcepts, "2"); e.Name != "Anulación de factura electrónica" {
		t.Errorf("credit note concept 2 = %q", e.Name)
	}
	// The double space is DIAN's own text; a single space gets notice CBF04.
	if e, _ := Get(CreditNoteConcepts, "3"); e.Name != "Rebaja  o descuento parcial o total" {
		t.Errorf("credit note concept 3 = %q", e.Name)
	}
	for _, code := range []string{"01-19.00", "01-0.00", "04-8.00", "05-15.00", "06-2.50"} {
		if !IsValid(TaxRates, code) {
			t.Errorf("tax_rates is missing %s", code)
		}
	}
	if e, _ := Get(AdjustmentNoteConcepts, "2"); e.Name != "Anulación del documento soporte en adquisiciones efectuadas a sujetos no obligados a expedir factura de venta o documento equivalente" {
		t.Errorf("adjustment note concept 2 = %q", e.Name)
	}
	if e, _ := Get(EquivalentDocumentNoteConcepts, "2"); e.Name != "Anulación del documento equivalente electrónico" {
		t.Errorf("equivalent document note concept 2 = %q", e.Name)
	}
	if e, _ := Get(DebitNoteConcepts, "3"); e.Name != "Cambio del valor" {
		t.Errorf("debit note concept 3 = %q", e.Name)
	}
}

// TestTaxRegimesIncludeVATPair locks in the @listName pair DIAN's own sample invoices use in
// cbc:TaxLevelCode: 48 (responsible for VAT) and 49, and checks the file is sorted by code.
func TestTaxRegimesIncludeVATPair(t *testing.T) {
	for _, code := range []string{"48", "49"} {
		if !IsValid(TaxRegimes, code) {
			t.Errorf("tax_regimes is missing code %q", code)
		}
	}

	raw, err := embeddedFS.ReadFile("catalogs/tax_regimes.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries []Entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(entries); i++ {
		if entries[i-1].Code >= entries[i].Code {
			t.Errorf("tax_regimes.json is not sorted by code: %q comes before %q", entries[i-1].Code, entries[i].Code)
		}
	}
}

// The rates in force follow Decreto 572 de 2025, its suspension and its return.
func TestWithholdingRatesOn(t *testing.T) {
	base := func(date, concept, payee string) int {
		t.Helper()
		found := -1
		for _, e := range WithholdingRatesOn(date) {
			if e.Concept == concept && e.Payee == payee && e.AnnualOverUVT == 0 {
				if found >= 0 {
					t.Fatalf("%s %s-%s: two rows in force", date, concept, payee)
				}
				found = e.MinBaseUVT
			}
		}
		if found < 0 {
			t.Fatalf("%s %s-%s: no row in force", date, concept, payee)
		}
		return found
	}
	cases := []struct {
		date              string
		compras, servicio int
	}{
		{"2025-05-31", 27, 4},
		{"2025-06-01", 10, 2},
		{"2026-05-07", 10, 2},
		{"2026-05-08", 27, 4},
		{"2026-06-30", 27, 4},
		{"2026-07-01", 10, 2},
		{"2026-11-29", 10, 2},
	}
	for _, c := range cases {
		if got := base(c.date, "compras", "declarante"); got != c.compras {
			t.Errorf("%s: compras base %d UVT, want %d", c.date, got, c.compras)
		}
		if got := base(c.date, "servicios", "no_declarante"); got != c.servicio {
			t.Errorf("%s: servicios base %d UVT, want %d", c.date, got, c.servicio)
		}
	}
	e, ok := Get(WithholdingRates, "servicios-no_declarante-2026-07-01")
	if !ok || e.RateBp != 600 || e.Type != "RETEFUENTE" || e.Source == "" {
		t.Errorf("servicios no declarante = %+v, want 6%% with its source", e)
	}
	if e, ok := Get(WithholdingRates, "honorarios-natural-over-3300"); !ok || e.RateBp != 1100 || e.AnnualOverUVT != 3300 {
		t.Errorf("honorarios above 3300 UVT = %+v", e)
	}
	if e, ok := Get(WithholdingRates, "indemnizacion_laboral-natural"); !ok || e.RateBp != 2000 || e.MinBaseUVT != 204 {
		t.Errorf("labor indemnity = %+v, want 20%% from 204 UVT", e)
	}
	// Every row has its rate, its payee and a valid period.
	for _, e := range All(WithholdingRates) {
		if e.RateBp <= 0 || e.Concept == "" || e.Payee == "" || e.Source == "" {
			t.Errorf("%s: incomplete row %+v", e.Code, e)
		}
		if e.ValidFrom != "" && e.ValidTo != "" && e.ValidTo < e.ValidFrom {
			t.Errorf("%s: ends before it starts", e.Code)
		}
	}
}

// TestRadianCatalogsMatchDianTables locks in DIAN tables 13.1.6 and 13.3.12, whose names go in
// the event's XML as they are.
func TestRadianCatalogsMatchDianTables(t *testing.T) {
	for code, name := range map[string]string{
		"030": "Acuse de recibo de Factura Electrónica de Venta",
		"031": "Reclamo de la Factura Electrónica de Venta",
		"032": "Recibo del bien o prestación del servicio",
		"033": "Aceptación expresa",
		"034": "Aceptación Tácita",
	} {
		if e, ok := Get(EventTypes, code); !ok || e.Name != name {
			t.Errorf("event %s = %q, %v; want %q", code, e.Name, ok, name)
		}
	}
	if n := len(All(ClaimReasons)); n != 4 {
		t.Errorf("claim_reasons has %d entries, want 4", n)
	}
	// The double space is DIAN's own text, as in credit note concept 3.
	if e, _ := Get(ClaimReasons, "03"); e.Name != "Mercancía  entregada parcialmente" {
		t.Errorf("claim reason 03 = %q", e.Name)
	}
	if e, _ := Get(ClaimReasons, "01"); e.Name != "Documento con inconsistencias" {
		t.Errorf("claim reason 01 = %q", e.Name)
	}
}

// TestHolidays recomputes every year of the catalog from Ley 51 de 1983 (fixed dates, dates
// moved to the next Monday, and Easter's), so a hand edit that breaks a year fails here.
func TestHolidays(t *testing.T) {
	byYear := map[int]map[string]bool{}
	for _, e := range All(Holidays) {
		if e.Year == 0 || e.Code[:4] != strconv.Itoa(e.Year) {
			t.Errorf("holiday %s has year %d", e.Code, e.Year)
		}
		if byYear[e.Year] == nil {
			byYear[e.Year] = map[string]bool{}
		}
		byYear[e.Year][e.Code] = true
	}
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	monday := func(d time.Time) time.Time { return d.AddDate(0, 0, (8-int(d.Weekday()))%7) }
	for y := 2024; y <= 2035; y++ {
		easter := easterSunday(y)
		want := []time.Time{
			day(y, 1, 1), monday(day(y, 1, 6)), monday(day(y, 3, 19)), easter.AddDate(0, 0, -3), easter.AddDate(0, 0, -2),
			day(y, 5, 1), easter.AddDate(0, 0, 43), easter.AddDate(0, 0, 64), easter.AddDate(0, 0, 71), monday(day(y, 6, 29)),
			day(y, 7, 20), day(y, 8, 7), monday(day(y, 8, 15)), monday(day(y, 10, 12)), monday(day(y, 11, 1)),
			monday(day(y, 11, 11)), day(y, 12, 8), day(y, 12, 25),
		}
		dates := map[string]bool{}
		for _, d := range want {
			dates[d.Format("2006-01-02")] = true
		}
		if len(byYear[y]) != len(dates) {
			t.Errorf("%d has %d holidays, want %d", y, len(byYear[y]), len(dates))
		}
		for _, d := range want {
			if !byYear[y][d.Format("2006-01-02")] {
				t.Errorf("%d is missing %s", y, d.Format("2006-01-02"))
			}
		}
	}
	// 2026 as published: Reyes on 12 January, Ascensión on 18 May, Cartagena on 16 November.
	for _, d := range []string{"2026-01-12", "2026-05-18", "2026-11-16"} {
		if !IsValid(Holidays, d) {
			t.Errorf("%s is not a holiday", d)
		}
	}
	if e, _ := Get(Holidays, "2025-06-30"); e.Name != "Sagrado Corazón de Jesús y San Pedro y San Pablo" {
		t.Errorf("30 June 2025 = %q; two holidays fell on it", e.Name)
	}
	if IsValid(Holidays, "2026-01-06") {
		t.Error("6 January 2026 moved to Monday 12")
	}
}

// easterSunday is the Gregorian Easter (the anonymous algorithm).
func easterSunday(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	dayOf := (h+l-7*m+114)%31 + 1
	return time.Date(y, time.Month(month), dayOf, 0, 0, 0, 0, time.UTC)
}

func TestBanks(t *testing.T) {
	kinds := map[string]int{}
	for _, e := range All(Banks) {
		if len(e.Code) != 4 || e.Name == "" || e.Description == "" {
			t.Errorf("bank %+v", e)
		}
		kinds[e.Type]++
	}
	want := map[string]int{"bank": 26, "financial_cooperative": 4, "financial_corporation": 1, "financing_company": 9, "sedpe": 1}
	for k, n := range want {
		if kinds[k] != n {
			t.Errorf("%d of type %s, want %d", kinds[k], k, n)
		}
	}
	if e, ok := Get(Banks, "1007"); !ok || e.Name != "Bancolombia" {
		t.Errorf("1007 = %+v", e)
	}
	if IsValid(Banks, "1000") {
		t.Error("the Banco de la República holds no accounts of people or companies")
	}
	if len(On(Banks, "2026-12-04")) != 40 || len(On(Banks, "2027-01-06")) != 41 {
		t.Error("Nu Colombia starts on 6 January 2027")
	}
}

// TestValues2027 keeps the values decreed for 2027: the minimum wage (Decreto 1985 de 2026), the
// transport allowance (Decreto 1986 de 2026) and the INC rates of the Ley 2646 de 2026.
func TestValues2027(t *testing.T) {
	if e, ok := Get(SMMLV, "2027"); !ok || e.Year != 2027 || e.ValueCents != 192774600 {
		t.Errorf("smmlv 2027 = %+v, %v; want 192774600 cents", e, ok)
	}
	if e, ok := Get(TransportAllowance, "2027"); !ok || e.Year != 2027 || e.ValueCents != 29425400 {
		t.Errorf("transport_allowance 2027 = %+v, %v; want 29425400 cents", e, ok)
	}
	for _, code := range []string{"04-8.00", "04-10.00", "04-16.00", "04-18.00"} {
		if !IsValid(TaxRates, code) {
			t.Errorf("tax_rates lacks %s", code)
		}
	}
}
