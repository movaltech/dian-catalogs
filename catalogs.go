// Package catalogs is the Go binding for this repository's reference catalogs: departments,
// municipalities, DIAN document/tax types, and the rest of catalogs/*.json. The JSON files
// remain the source of truth (consumable by any language, e.g. via jsDelivr) — this package
// only embeds them and adds typed, in-memory lookups for Go consumers.
package catalogs

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Catalog IDs, as listed in index.json.
const (
	Countries           = "countries"
	Currencies          = "currencies"
	Departments         = "departments"
	Municipalities      = "municipalities"
	DianDocumentTypes   = "dian_document_types"
	DianTaxTypes        = "dian_tax_types"
	IdentificationTypes = "identification_types"
	ItemStandards       = "item_standards"
	LiabilityCodes      = "liability_codes"
	PaymentMethods      = "payment_methods"
	PaymentTerms        = "payment_terms"
	TaxRegimes          = "tax_regimes"
	UnitMeasures        = "unit_measures"
	CIIUCodes           = "ciiu_codes"

	// WithholdingConcepts, UVT, IncomeTaxRates, ARLRates and SMMLV are
	// Colombian tax/labor values set by law rather than by DIAN's
	// electronic-invoicing Anexo Técnico, but the same shape applies: a
	// flat, versioned lookup that changes at most once a year, with no
	// relational need beyond "look this code up". WithholdingConcepts'
	// code is compound, "{concepto}-{JURIDICA|NATURAL|BOTH}" (e.g.
	// "01-JURIDICA", "04-BOTH"), because the source table gives some
	// concepts a different rate for a declarante (JURIDICA) vs. a
	// no-declarante (NATURAL) and others a single rate for both --  a
	// caller resolves which applies first, then looks up the composite
	// code (falling back to the "-BOTH" suffix for concepts that never
	// split). UVT/IncomeTaxRates/SMMLV key by year alone (e.g. "2025");
	// ARLRates by "{year}-{risk_class}" (e.g. "2025-III").
	//
	// Deprecated: WithholdingConcepts mixes the declarante with the persona jurídica, keeps
	// the bases in force before Decreto 572 de 2025, and carries PUC accounts and reference
	// ReteICA rates that are not DIAN's tables. Use WithholdingRates; it is removed in v3.
	WithholdingConcepts = "withholding_concepts"
	UVT                 = "uvt"
	IncomeTaxRates      = "income_tax_rates"
	ARLRates            = "arl_rates"
	SMMLV               = "smmlv"

	// PlasticBagTax is the national consumption tax on plastic bags (dian_tax_types "22", art.
	// 512-15 of the Estatuto Tributario): ValueCents is the tax per bag in force in Year. DIAN
	// certifies the next year's rate every December by circular, updated with the CPI and
	// rounded to the nearest peso. It keys by year alone (e.g. "2026"), as UVT does.
	PlasticBagTax = "plastic_bag_tax"

	// WithholdingRates are the rates of retención en la fuente (renta) and ReteIVA a
	// withholding agent applies, one row per concept, payee and period in force: Concept
	// ("compras", "servicios", "honorarios"…), Payee ("declarante", "no_declarante",
	// "juridica", "natural" or "any"), RateBp, MinBaseUVT (the base below which nothing is
	// withheld), AnnualOverUVT (when the rate only applies above a year's payments to the
	// payee), ValidFrom and ValidTo (inclusive dates, empty when open) and Source (the
	// articles of law it comes from). A rate can change in the middle of a year, as Decreto 572
	// de 2025 did, so a caller picks the rows in force on the payment's date with
	// WithholdingRatesOn. The code is "{concept}-{payee}", plus "-{valid_from}" for a period.
	WithholdingRates = "withholding_rates"

	// CreditNoteConcepts and DebitNoteConcepts are the correction concepts of DIAN tables
	// 13.2.4 and 13.2.5 (cac:DiscrepancyResponse/cbc:ResponseCode). DIAN rejects a note whose
	// cbc:Description is not the exact Name of its code (rule CBF04), accents included, so a
	// caller should send Name as is instead of typing it.
	CreditNoteConcepts = "credit_note_concepts"
	DebitNoteConcepts  = "debit_note_concepts"

	// AdjustmentNoteConcepts are the correction concepts of the adjustment note to the support
	// document (table 16.2.4 of the support document annex V1.1,
	// cac:DiscrepancyResponse/cbc:ResponseCode). Unlike the invoice notes, its cbc:Description
	// is free text of 20 to 5000 characters (rule NSBF04), so names 4 and 5 are too short to be
	// sent as the description by themselves.
	AdjustmentNoteConcepts = "adjustment_note_concepts"

	// EquivalentDocumentNoteConcepts are the correction concepts of the adjustment notes to the
	// Documento Equivalente Electrónico, credit and debit alike (table 16.6 of the equivalent
	// document annex V1.0, cac:DiscrepancyResponse/cbc:ResponseCode). Their cbc:Description is
	// free text of 20 to 5000 characters (rules NABF04 and NADBF04), as in the support document's.
	EquivalentDocumentNoteConcepts = "equivalent_document_note_concepts"

	// AllowanceChargeCodes are the discount and charge codes of DIAN table 13.3.8
	// (cac:AllowanceCharge/cbc:AllowanceChargeReasonCode): 00 and 01 are discounts, 02 and 03
	// charges. DIAN requires one on every document-level discount (rule FAQ04).
	AllowanceChargeCodes = "allowance_charge_codes"

	// TaxRates are the percent rates DIAN table 13.3.11 allows in cbc:Percent for IVA (01),
	// INC (04), ReteIVA (05) and ReteRenta (06); DIAN notifies a rate outside the table. The
	// code is compound, "{tax}-{rate}" with the rate at 2 decimals (e.g. "01-19.00"). Taxes
	// with nominal values (INPP, IBUA, ICL) and other taxes are not in it.
	TaxRates = "tax_rates"

	// EventTypes are the events of an electronic document (DIAN table 13.1.6,
	// cac:DocumentResponse/cac:Response/cbc:ResponseCode): DIAN's own 02 and 04, and the RADIAN
	// events 030 to 034 (acuse de recibo, reclamo, recibo del bien, aceptación expresa and
	// tácita). The receiver of an invoice registers 030 to 033; its issuer registers 034.
	EventTypes = "event_types"

	// ClaimReasons are the reasons of the Reclamo event (031), DIAN table 13.3.12: the code goes
	// in cbc:ResponseCode/@listID and the Name, exactly as written (code 03 has DIAN's double
	// space), in @name.
	ClaimReasons = "claim_reasons"

	// Holidays are Colombia's public holidays (Ley 51 de 1983), one row per date: the code is the
	// date ("2026-01-12"), Year its year and Name the holiday. Seven of them move to the next
	// Monday and three follow Easter. A caller counts business days with them, such as the three
	// a buyer has to claim an invoice after receiving the goods (Decreto 1074 de 2015, art.
	// 2.2.2.53.4): IsValid(Holidays, date) says whether a date is one. Weekends are not listed.
	Holidays = "holidays"

	// TransportAllowance is the monthly auxilio de transporte of each year, keyed by year like
	// SMMLV: ValueCents is paid to whoever earns up to two minimum wages (Ley 15 de 1959).
	TransportAllowance = "transport_allowance"

	// PayrollPeriods, ContractTypes, WorkerTypes, WorkerSubtypes, DisabilityTypes,
	// PayrollXMLTypes and PayrollNoteTypes are tables 5.5.1 to 5.5.8 of the electronic payroll
	// annex V1.0 (Resolución 000013 de 2021), keyed by DIAN's code.
	PayrollPeriods   = "payroll_periods"
	ContractTypes    = "contract_types"
	WorkerTypes      = "worker_types"
	WorkerSubtypes   = "worker_subtypes"
	DisabilityTypes  = "disability_types"
	PayrollXMLTypes  = "payroll_xml_types"
	PayrollNoteTypes = "payroll_note_types"

	// OvertimeTypes is table 5.5.5: Concept is the XML element (HED, HEN, HRN, HEDDF, HRDDF,
	// HENDF, HRNDF) and RateBp the table's Porcentaje, the one rule NIE077 requires in the
	// element's @Porcentaje. It keeps the 75% Sunday surcharge of 2021; what is paid by law is in
	// OvertimeRates.
	OvertimeTypes = "overtime_types"

	// OvertimeRates are the surcharges paid by law over the ordinary hour (CST arts. 168 and
	// 179, Ley 2466 de 2025), one row per OvertimeTypes code (Concept) and period in force
	// (ValidFrom, ValidTo). A combined one (Sunday overtime) adds the Sunday surcharge to the
	// overtime one, as table 5.5.5 does. The code is the type's code, plus "-{valid_from}" for a
	// period. On(OvertimeRates, date) returns the ones in force.
	OvertimeRates = "overtime_rates"

	// WorkingTime holds the legal working time by period in force: Concept "weekly_hours" (the
	// maximum ordinary week, Ley 2101 de 2021), "night_start" and "night_end" (the hour night
	// work starts and ends, Ley 2466 de 2025), each with Hours.
	WorkingTime = "working_time"

	// LaborIndemnity holds the days of salary of the indemnity for a contract ended without just
	// cause (CST art. 64, as Ley 789 de 2002 left it), one row per Concept: "threshold_smmlv"
	// (FromSMMLV, the salary that splits the indefinite contracts' two tables),
	// "indefinite_low_first_year" and "indefinite_low_each_year" (Days under it),
	// "indefinite_high_first_year" and "indefinite_high_each_year" (Days from it) and
	// "work_minimum_days" (the least a work contract pays). The fixed term pays the time left and
	// needs no row. Workers with ten years of service on 27 December 2002 keep the earlier
	// regime, which is not here.
	LaborIndemnity = "labor_indemnity"

	// LaborRiskActivities is the Tabla de Clasificación de Actividades Económicas of the Sistema
	// General de Riesgos Laborales (Decreto 768 de 2022): the 7-digit code of a work centre's
	// activity, whose first digit is its risk class (RiskClass "I" to "V"), its next four the CIIU
	// it belongs to (Concept, the CIIU Rev. 4 A.C. the decree took) and its last two the
	// subactivity. Taken from the decree's scanned text and checked (see the changelog).
	LaborRiskActivities = "labor_risk_activities"

	// PilaContributorTypes, PilaContributorSubtypes, PilaContributorClasses and PilaContributorKinds
	// are the PILA's tables of Anexo Técnico 2 of Resolución 2388 de 2016 del Ministerio de Salud
	// (version 30, 24 July 2026): the tipo de cotizante (record 2, field 5, two digits: "01"
	// dependiente), its subtipo (field 6, "00" none), the clase de aportante (A, B, C, D, I) and the
	// tipo de aportante ("1" empleador).
	PilaContributorTypes    = "pila_contributor_types"
	PilaContributorSubtypes = "pila_contributor_subtypes"
	PilaContributorClasses  = "pila_contributor_classes"
	PilaContributorKinds    = "pila_contributor_kinds"

	// PayrollWithholdingTable is the monthly withholding table on labor income of art. 383 of
	// the Estatuto Tributario (procedure 1): for a taxable income above FromUVT and up to ToUVT
	// (0 when open), the withholding is RateBp of the excess over FromUVT plus PlusUVT, in UVT.
	// Each table has its period (ValidFrom, ValidTo): the Ley 2010 de 2019's until 2026, the Ley
	// 2646 de 2026's from 2027, with codes "{range}-{valid_from}". On(PayrollWithholdingTable,
	// date) returns the one in force.
	PayrollWithholdingTable = "payroll_withholding_table"

	// SolidarityFundRates are the employee's contribution to the Fondo de Solidaridad Pensional
	// (Ley 797 de 2003): RateBp for a contribution base from FromSMMLV up to less than ToSMMLV
	// minimum wages (0 when open). Below 4 there is none.
	SolidarityFundRates = "solidarity_fund_rates"

	// PayrollContributionRates are the social security and parafiscal rates over the
	// contribution base, keyed by "{concept}-{payee}": Concept "health", "pension",
	// "family_fund", "icbf" or "sena", Payee "employee" or "employer", RateBp and Source.
	// The employee's health is here until 2026 (ValidTo) and in PayrollHealthEmployeeRates from
	// 2027. The exemption of art. 114-1 ET is in PayrollExemption. ARL is in ARLRates.
	PayrollContributionRates = "payroll_contribution_rates"

	// PayrollHealthEmployeeRates is the employee's health contribution by contribution base:
	// RateBp for a base above FromSMMLV and up to ToSMMLV minimum wages, both inclusive of the
	// upper end (0 when open; the base itself stops at 25). Until 2026 it is one row of 4% for
	// any base; from 2027 the scale of the Ley 2646 de 2026, 4% to 6,5%. Pick the rows of a date
	// with On.
	PayrollHealthEmployeeRates = "payroll_health_employee_rates"

	// PayrollExemption is the exemption of the employer's health, ICBF and SENA of art. 114-1 ET,
	// by period (pick with On). Concept "threshold": ToSMMLV minimum wages, and Type "under"
	// (until 2026: exempt below it, all paid at or above it) or "up_to" (from 2027: exempt up to
	// it; above it, only the excess of the base over it pays, at the marginal rates). Concepts
	// "health", "icbf" and "sena", from 2027: those marginal rates (RateBp).
	PayrollExemption = "payroll_exemption"

	// PayrollWithholdingLimits are the limits of the reliefs of the withholding on labor income:
	// "exempt_income", the 25% exempt income (RateBp) up to CapUVT a year (art. 206 num. 10 ET),
	// and "total_relief", every deduction and exempt income together up to RateBp of the net
	// income and CapUVT a year (art. 336 ET), by Concept and period: 790 and 1.340 UVT until
	// 2026, 630 and 1.180 UVT from 2027 (Ley 2646 de 2026). Pick them with On.
	PayrollWithholdingLimits = "payroll_withholding_limits"

	// SocialSecurityEntities are the administrators of social security and the family funds by
	// their PILA code (the UGPP's list of 2024): Type is "AFP" (pension funds, some of which also
	// keep severance), "ARL" (occupational risks), "CCF" (family funds), "EPS" (health) or "FCE"
	// (a severance fund that takes no pension, the Fondo Nacional del Ahorro, which has no PILA
	// code and is keyed by its NIT without the check digit). A contract names its EPS, pension
	// fund, severance fund, ARL and family fund with them. SeveranceName is set on the funds that
	// keep severance (SeveranceFunds lists them). A family fund's
	// DepartmentCodes are the departments it operates in (the UGPP's list of family funds of 14
	// January 2026): an employer affiliates to one of the city where the salaries are earned
	// (Ley 21 de 1982, art. 15); FamilyFundsIn lists those of a department.
	SocialSecurityEntities = "social_security_entities"

	// ExogenousFormats are the formats of the información exógena (Resolución 000227 de 2025,
	// Título 3) by version, keyed by "{format}-v{version}" ("1001-v11"): Concept is the format,
	// Version its version, and ValidFrom/ValidTo the tax years it applies to (1 January to 31
	// December). ExogenousFormat picks the one of a tax year.
	ExogenousFormats = "exogenous_formats"

	// TaxFormLines are the numbered lines (casillas) of the DIAN's forms whose amounts the
	// platform computes: Concept is the form ("350" the monthly withholding return, "300" the
	// VAT return, "220" the certificate of labor income and withholdings), Line its casilla, Type
	// what it holds ("base", "withholding", "deduction", "penalty", "total"; the 300's "credit",
	// "debit", "base_debit" and "manual"; the 220's "income" and "contribution"), Section and
	// Payee ("JURIDICA" or "NATURAL") where it sits, Formula the casillas a total adds or
	// subtracts ("+131+132-133"), Nonnegative a total the instructions write as zero when it
	// comes out below zero, and Sources the columns of format 2276 a casilla of the 220 adds up.
	// It keys by "{form}-{line}-{valid_from}": a new version of a form is a new set of rows (in
	// Go, TaxForm("350", "2026-07-01")).
	TaxFormLines = "tax_form_lines"

	// ExogenousConcepts are the concepts of formats 1001, 1003, 1007, 1008 and 1009 by their
	// code (they do not repeat across formats): Type is the format, Name and Description the
	// official text, and ValidFrom/ValidTo the tax years a concept added or removed by a later
	// resolution applies to.
	ExogenousConcepts = "exogenous_concepts"

	// ExogenousThresholds are the exógena's amounts in UVT of the tax year: who must report
	// ("obligation-gross_income", MinBaseUVT of gross income) and the cuantías menores of each
	// format ("minor_amounts-{format}", MinBaseUVT below which the third parties are reported
	// together as 222222222; none for the formats whose rule is the unidentified buyer).
	ExogenousThresholds = "exogenous_thresholds"

	// ExogenousDocumentTypes are the third party's document types of the exógena (art.
	// 1.3.10.1): Type lists the tables a type belongs to, "1,2", or "1" for 43 (cuantías menores
	// and foreign third parties without a tax number), which only table 1 has. Each format says
	// its table in ExogenousFormats' DocumentTable.
	ExogenousDocumentTypes = "exogenous_document_types"

	// ExogenousInformantEntities are the kinds of informant of format 2276 ("1" Informante
	// general), as the DIAN's prevalidador lists them.
	ExogenousInformantEntities = "exogenous_informant_entities"

	// Banks are the banks and financial entities where a person or a company holds an account,
	// keyed by their compensation code in CENIT, the Banco de la República's ACH (Bancolombia
	// "1007"), the code a bank transfer or a payroll payment file names. Type says the kind of
	// entity: "bank", "financial_cooperative", "financial_corporation", "financing_company" or
	// "sedpe"; ValidFrom, when it starts to operate in CENIT (pick the banks of a date with On).
	// The description names its electronic deposit, if any (Daviplata is Davivienda's). The
	// Banco de la República itself, the State's entities and the PILA operators are left out.
	Banks = "banks"
)

// Entry is a single row of a catalog. Not every catalog populates every field: DepartmentCode
// is only set for Municipalities (relating each one back to a Departments entry),
// DepartmentCodes only for the family funds of SocialSecurityEntities, Symbol only
// for Currencies, AgencyID only for ItemStandards (the DIAN table 13.3.5 agency each standard
// belongs to, e.g. "10" for UNSPSC), and the accounting/labor fields below only for
// WithholdingConcepts/UVT/IncomeTaxRates/ARLRates/SMMLV -- a field left empty for a given
// catalog simply isn't part of its shape, the same way Description is empty for Countries.
type Entry struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// Short is the abbreviation people know a code by, for labels, totals and PDFs: "CC" for a
	// cédula, "ReteFuente" for tax 06 (whose Name, as the annex writes it, is "ReteRenta"). It is
	// set by DianTaxTypes, IdentificationTypes and DianDocumentTypes on every row; Name stays the
	// annex's, the one an XML carries.
	Short          string `json:"short,omitempty"`
	Description    string `json:"description"`
	DepartmentCode string `json:"department_code,omitempty"`
	// DepartmentCodes are the Departments a family fund (SocialSecurityEntities, type "CCF")
	// operates in; Bogotá's funds also serve Cundinamarca.
	DepartmentCodes []string `json:"department_codes,omitempty"`
	Symbol          string   `json:"symbol,omitempty"`
	AgencyID        string   `json:"agency_id,omitempty"`

	// Year is set by UVT, IncomeTaxRates, ARLRates, SMMLV and PlasticBagTax -- the same
	// value already encoded in Code, kept as its own typed field so a
	// caller doesn't need to parse it back out.
	Year int `json:"year,omitempty"`
	// RateBp is a rate in basis points (1/100 of a percent): a
	// withholding tax rate (WithholdingConcepts), the general corporate
	// income tax rate (IncomeTaxRates), or an occupational-risk (ARL)
	// contribution rate (ARLRates).
	RateBp int `json:"rate_bp,omitempty"`
	// MinBaseUVT is set by WithholdingConcepts: the minimum
	// transaction base, in UVT, below which the withholding does not
	// apply. 0 means no minimum. ExogenousThresholds use it for their
	// amount in UVT.
	MinBaseUVT int `json:"min_base_uvt,omitempty"`
	// AccountPayable/AccountReceivable are set only by
	// WithholdingConcepts: the PUC (Colombian chart of accounts, kept in
	// github.com/movaltech/accounting) codes this concept posts to when the company is the withholding agent
	// (AccountPayable, a liability to DIAN) versus when it is the one
	// withheld from (AccountReceivable, an advance tax credit).
	AccountPayable    string `json:"account_payable,omitempty"`
	AccountReceivable string `json:"account_receivable,omitempty"`
	// ApplicableTo is set only by WithholdingConcepts: "JURIDICA",
	// "NATURAL", or "BOTH" -- see WithholdingConcepts' own doc comment
	// for how this relates to Code.
	ApplicableTo string `json:"applicable_to,omitempty"`
	// RiskClass is set only by ARLRates: "I" through "V", lowest to
	// highest occupational risk.
	RiskClass string `json:"risk_class,omitempty"`
	// ValueCents is a monetary amount in Colombian peso cents: the UVT's
	// own value (UVT), the minimum wage (SMMLV) or the tax per plastic
	// bag (PlasticBagTax) for Year.
	ValueCents int64 `json:"value_cents,omitempty"`
	// Type is set by WithholdingConcepts and WithholdingRates: "RETEFUENTE", "RETEIVA", or
	// "RETEICA" (only WithholdingConcepts); by SocialSecurityEntities: "AFP", "ARL", "CCF"
	// or "EPS"; and by Banks, the kind of entity.
	Type string `json:"type,omitempty"`

	// Concept, Payee, AnnualOverUVT, ValidFrom, ValidTo and Source are set only by
	// WithholdingRates (see its doc comment). RateBp and MinBaseUVT carry its rate and base.
	Concept       string `json:"concept,omitempty"`
	Payee         string `json:"payee,omitempty"`
	AnnualOverUVT int    `json:"annual_over_uvt,omitempty"`
	ValidFrom     string `json:"valid_from,omitempty"`
	ValidTo       string `json:"valid_to,omitempty"`
	Source        string `json:"source,omitempty"`

	// FromUVT, ToUVT and PlusUVT are set only by PayrollWithholdingTable, FromSMMLV and ToSMMLV
	// only by SolidarityFundRates, PayrollHealthEmployeeRates and PayrollExemption (see their
	// doc comments). A To of 0 means the range is open.
	FromUVT   int `json:"from_uvt,omitempty"`
	ToUVT     int `json:"to_uvt,omitempty"`
	PlusUVT   int `json:"plus_uvt,omitempty"`
	FromSMMLV int `json:"from_smmlv,omitempty"`
	ToSMMLV   int `json:"to_smmlv,omitempty"`
	// Hours is set only by WorkingTime: the weekly hours, or the hour of the day (0-23) night
	// work starts or ends.
	Hours int `json:"hours,omitempty"`
	// Days is set only by LaborIndemnity: the days of salary of a concept.
	Days int `json:"days,omitempty"`
	// CapUVT is set only by PayrollWithholdingLimits: the annual limit, in UVT.
	CapUVT int `json:"cap_uvt,omitempty"`
	// Version is set only by ExogenousFormats: the format's version.
	Version int `json:"version,omitempty"`
	// DocumentTable is set only by ExogenousFormats: the table of ExogenousDocumentTypes the
	// format's third parties take their type from (1 or 2, art. 1.3.10.1).
	DocumentTable int `json:"document_table,omitempty"`
	// ExogenousCode is set only by Countries: the country's numeric code in the DIAN's table of
	// the exógena (Colombia 169), which is not the ISO code the invoice uses.
	ExogenousCode string `json:"exogenous_code,omitempty"`

	// Line, Section, Formula, Nonnegative and Sources are set only by TaxFormLines (see its doc
	// comment).
	Line        int      `json:"line,omitempty"`
	Section     string   `json:"section,omitempty"`
	Formula     string   `json:"formula,omitempty"`
	Nonnegative bool     `json:"nonnegative,omitempty"`
	Sources     []string `json:"sources,omitempty"`

	// SeveranceName is set only by SocialSecurityEntities, on the funds that keep severance: the
	// name the PILA operators' severance upload file gives the fund ("PORVENIR", "FNA"), written
	// as their validators expect it, in upper case without accents.
	SeveranceName string `json:"severance_name,omitempty"`
}

// InForce reports whether an entry with ValidFrom and ValidTo (inclusive "YYYY-MM-DD"
// dates, empty when open) is in force on date, given as "YYYY-MM-DD". An entry without
// either date is always in force.
func (e Entry) InForce(date string) bool {
	return (e.ValidFrom == "" || e.ValidFrom <= date) && (e.ValidTo == "" || date <= e.ValidTo)
}

// ExogenousFormat returns the version of an exógena format (its code, "1001") that applies to
// a tax year, and false when the catalog has none for that year.
func ExogenousFormat(format string, year int) (Entry, bool) {
	date := fmt.Sprintf("%04d-07-01", year)
	for _, e := range On(ExogenousFormats, date) {
		if e.Concept == format {
			return e, true
		}
	}
	return Entry{}, false
}

// ExogenousCountryOf returns the exógena's code of a country of Countries by its ISO 3166-1
// alpha-2 code ("CO" gives "169"), and false for a country without one.
func ExogenousCountryOf(iso string) (string, bool) {
	e, ok := Get(Countries, strings.ToUpper(iso))
	if !ok || e.ExogenousCode == "" {
		return "", false
	}
	return e.ExogenousCode, true
}

// ExogenousDocumentTypesOf returns the document types a format's table (1 or 2, its
// DocumentTable) accepts, sorted by code.
func ExogenousDocumentTypesOf(table int) []Entry {
	var out []Entry
	for _, e := range All(ExogenousDocumentTypes) {
		for _, t := range strings.Split(e.Type, ",") {
			if t == strconv.Itoa(table) {
				out = append(out, e)
			}
		}
	}
	return out
}

// TaxForm returns the lines of a DIAN form (its number, "350") in force on date ("YYYY-MM-DD"),
// sorted by casilla.
func TaxForm(form, date string) []Entry {
	var out []Entry
	for _, e := range On(TaxFormLines, date) {
		if e.Concept == form {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// WithholdingRatesOn returns the WithholdingRates rows in force on date ("YYYY-MM-DD"),
// sorted by code.
func WithholdingRatesOn(date string) []Entry {
	return On(WithholdingRates, date)
}

// On returns the entries of a catalog in force on date ("YYYY-MM-DD"), sorted by code: the
// ones whose ValidFrom and ValidTo include it, and those without either.
func On(catalogID, date string) []Entry {
	var out []Entry
	for _, e := range All(catalogID) {
		if e.InForce(date) {
			out = append(out, e)
		}
	}
	return out
}

//go:embed index.json catalogs/*.json
var embeddedFS embed.FS

type indexEntry struct {
	ID          string  `json:"id"`
	File        string  `json:"file"`
	Description string  `json:"description"`
	Rows        int     `json:"rows"`
	Source      *Source `json:"source,omitempty"`
}

type indexFile struct {
	Version  string       `json:"version"`
	Updated  string       `json:"updated"`
	Catalogs []indexEntry `json:"catalogs"`
}

// Source is where a catalog's data comes from, as index.json records it.
type Source struct {
	// Document is the annex, standard or rule the catalog follows, with its version, e.g.
	// "Anexo Técnico de Factura Electrónica de Venta V1.9".
	Document string `json:"document"`
	// Reference is the table, article or field within Document, e.g. "tabla 13.3.6". Empty when
	// the whole document is the source.
	Reference string `json:"reference,omitempty"`
}

// catalog is one catalog of index.json, read from its file the first time it is used.
type catalog struct {
	entry  indexEntry
	once   sync.Once
	byCode map[string]Entry
	sorted []Entry // byCode's entries sorted by code
}

var (
	indexOnce sync.Once
	index     indexFile
	byID      map[string]*catalog
)

// loadIndex reads index.json once. The data is embedded and checked by the tests, so a failure
// here is a broken build of this package: it panics, as reading it at init did.
func loadIndex() {
	indexOnce.Do(func() {
		raw, err := embeddedFS.ReadFile("index.json")
		if err != nil {
			panic(fmt.Errorf("catalogs: reading index.json: %w", err))
		}
		if err := json.Unmarshal(raw, &index); err != nil {
			panic(fmt.Errorf("catalogs: parsing index.json: %w", err))
		}
		byID = make(map[string]*catalog, len(index.Catalogs))
		for _, c := range index.Catalogs {
			byID[c.ID] = &catalog{entry: c}
		}
	})
}

// lookup returns the catalog with the given ID, loaded, or nil when index.json has none.
func lookup(catalogID string) *catalog {
	loadIndex()
	c, ok := byID[catalogID]
	if !ok {
		return nil
	}
	c.once.Do(func() {
		data, err := embeddedFS.ReadFile(c.entry.File)
		if err != nil {
			panic(fmt.Errorf("catalogs: reading %s (catalog %q): %w", c.entry.File, c.entry.ID, err))
		}
		var entries []Entry
		if err := json.Unmarshal(data, &entries); err != nil {
			panic(fmt.Errorf("catalogs: parsing %s (catalog %q): %w", c.entry.File, c.entry.ID, err))
		}
		c.byCode = make(map[string]Entry, len(entries))
		for _, e := range entries {
			c.byCode[e.Code] = e
		}
		c.sorted = make([]Entry, 0, len(c.byCode))
		for _, e := range c.byCode {
			c.sorted = append(c.sorted, e)
		}
		sort.Slice(c.sorted, func(i, j int) bool { return c.sorted[i].Code < c.sorted[j].Code })
	})
	return c
}

// Version returns the version of the catalogs, as index.json records it (the release, e.g.
// "2.18.0"), and the date of that release.
func Version() (version, updated string) {
	loadIndex()
	return index.Version, index.Updated
}

// CatalogSource returns where a catalog's data comes from. ok is false when the catalog ID is
// unknown or index.json records no source for it yet.
func CatalogSource(catalogID string) (source Source, ok bool) {
	loadIndex()
	c, found := byID[catalogID]
	if !found || c.entry.Source == nil {
		return Source{}, false
	}
	return *c.entry.Source, true
}

// Get returns the entry for code in the given catalog. ok is false if the catalog ID is
// unknown or the code does not exist in it.
func Get(catalogID, code string) (entry Entry, ok bool) {
	c := lookup(catalogID)
	if c == nil {
		return Entry{}, false
	}
	entry, ok = c.byCode[code]
	return entry, ok
}

// IsValid reports whether code exists in the given catalog.
func IsValid(catalogID, code string) bool {
	_, ok := Get(catalogID, code)
	return ok
}

// IsValidMunicipality reports whether code is a known municipality belonging to department
// departmentCode.
func IsValidMunicipality(code, departmentCode string) bool {
	entry, ok := Get(Municipalities, code)
	return ok && entry.DepartmentCode == departmentCode
}

// FamilyFundsIn returns the family funds (SocialSecurityEntities of type "CCF") that operate in
// a department, by its code ("76"), sorted by code; none for a department without its own fund,
// whose employers go to the nearest one.
func FamilyFundsIn(departmentCode string) []Entry {
	var out []Entry
	for _, e := range All(SocialSecurityEntities) {
		if e.Type == "CCF" && slices.Contains(e.DepartmentCodes, departmentCode) {
			out = append(out, e)
		}
	}
	return out
}

// SeveranceFunds returns the funds a worker can choose for their severance (SocialSecurityEntities
// with a SeveranceName: the pension funds that also keep it and the Fondo Nacional del Ahorro),
// sorted by code.
func SeveranceFunds() []Entry {
	var out []Entry
	for _, e := range All(SocialSecurityEntities) {
		if e.SeveranceName != "" {
			out = append(out, e)
		}
	}
	return out
}

// All returns every entry in the given catalog, sorted by code. A nil slice means the catalog
// ID is unknown. The slice is the caller's: changing it does not change the catalog.
func All(catalogID string) []Entry {
	c := lookup(catalogID)
	if c == nil {
		return nil
	}
	return slices.Clone(c.sorted)
}

// CatalogIDs returns every known catalog ID, as declared in index.json, sorted.
func CatalogIDs() []string {
	loadIndex()
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
