# dian-catalogs

Reference catalogs for Colombian tax/labor/accounting compliance — DIAN (Dirección
de Impuestos y Aduanas Nacionales) electronic invoicing data (departments,
municipalities, document types, units of measure, tax types, and more) and other
values set by Colombian law that
change on the same yearly cadence (UVT, income tax rate, withholding concepts, ARL
rates, SMMLV) — as plain JSON files, versioned with git tags.

This repository is **data only**: JSON files embedded in a Go package that adds typed lookups.
There is no business logic and no framework dependency. It is the single, versioned source of
those tables for `cofacture` and the systems built on it, instead of each one keeping its own
copy and letting the copies drift apart.

---

## Contents

See [`index.json`](index.json) for the full list of available catalogs. Each one
lives at `catalogs/<name>.json` as an array of objects, most commonly shaped as
`{code, name, description}`:

```json
[
    { "code": "05", "name": "Antioquia", "description": "Departamento de Antioquia" },
    { "code": "08", "name": "Atlántico", "description": "Departamento del Atlántico" }
]
```

`municipalities.json` additionally carries `department_code`, relating each entry
back to `departments.json`. `dian_tax_types.json`, `identification_types.json` and
`dian_document_types.json` carry `short`, the abbreviation people know each code by
("ReteFuente", "CC", "Nota crédito"), for labels; `name` stays the annex's. The chart of accounts (PUC) is not here: it lives with
the accounting engine, in `github.com/movaltech/accounting`. A few catalogs
key by something other than a plain DIAN code: `uvt`, `income_tax_rates`, `smmlv` and
`plastic_bag_tax` key by year (e.g. `"2025"`); `arl_rates` keys by `"{year}-{risk_class}"`
(e.g. `"2025-III"`); `withholding_concepts` keys by
`"{concepto}-{JURIDICA|NATURAL|BOTH}"` (e.g. `"01-JURIDICA"`, `"04-BOTH"`), since some
withholding concepts have a different rate for a declarante than a no-declarante and
others share one rate for both. `withholding_concepts` is deprecated (removed in v3): use
`withholding_rates`, keyed by `"{concept}-{payee}"` plus `"-{valid_from}"` for each period,
since a rate can change in the middle of a year (Decreto 572 de 2025). In Go,
`WithholdingRatesOn("2026-07-01")` returns the rows in force on that date.
`event_types` (table 13.1.6) and `claim_reasons` (table 13.3.12) are the RADIAN events and
the reasons of a claim (event 031); their names go in the event's XML exactly as written.
`holidays` keys by date (`"2026-01-12"`): Colombia's public holidays per year, for counting
business days; weekends are not listed.
The payroll catalogs follow the electronic payroll annex V1.0 (tables 5.5.1 to 5.5.8:
`payroll_periods`, `contract_types`, `worker_types`, `worker_subtypes`, `overtime_types`,
`disability_types`, `payroll_xml_types`, `payroll_note_types`) and the labor law:
`transport_allowance` keys by year; `overtime_rates` and `working_time` key by concept plus
`"-{valid_from}"` for each period, since Ley 2466 de 2025 raises the Sunday surcharge every
July and Ley 2101 de 2021 shortens the week (in Go, `On(OvertimeRates, date)`);
`payroll_withholding_table` (art. 383 ET, in UVT), `solidarity_fund_rates` (in minimum wages),
`payroll_contribution_rates` (`"{concept}-{payee}"`) and `payroll_health_employee_rates` (the
employee's health by base in minimum wages) carry the rates over the base, and
`payroll_exemption` the exemption of art. 114-1 ET; the withholding table, the employee's
health and the exemption change on 1 January 2027 (Ley 2646 de 2026), so pick them with `On`.
`labor_risk_activities` keys by the 7-digit code of Decreto 768 de 2022 (risk class, CIIU and
subactivity) and says the risk class (`risk_class`) and the CIIU (`concept`) of each. The PILA's
tables of Anexo Técnico 2 of Resolución 2388 de 2016 are `pila_contributor_types`,
`pila_contributor_subtypes`, `pila_contributor_classes` and `pila_contributor_kinds`.
`labor_indemnity` keys by concept: the days of salary of the indemnity of CST art. 64 for a
contract ended without just cause (`days`), and the minimum wages that split its two tables.
`overtime_types` keeps the annex's Porcentaje, which DIAN requires in the XML (rule NIE077),
while `overtime_rates` is what is paid. `payroll_withholding_limits` carries `exempt_income` and
`total_relief`, the limits of the withholding's reliefs, by concept and period.
`social_security_entities` keys by PILA code (`"EPS037"`, `"14-23"`), with `type` AFP,
ARL, CCF or EPS; each family fund carries `department_codes`, the departments it operates in
(in Go, `FamilyFundsIn("76")`). The Fondo Nacional del Ahorro, which has no PILA code, keys by
its NIT (`"899999284"`) with `type` FCE. Every fund that keeps severance carries
`severance_name`, the name the PILA operators' severance upload file gives it (`"PORVENIR"`,
`"FNA"`; in Go, `SeveranceFunds()`).
`banks` keys by the CENIT compensation code of the Banco de la República (Bancolombia `"1007"`),
with `type` the kind of entity and `valid_from` when it starts to operate in CENIT.
`tax_form_lines` keys by `"{form}-{line}-{valid_from}"`: the casillas of the DIAN's forms
whose amounts a system computes, the 350 (monthly withholding return, form of 2026), the 300 (VAT
return, form of Resolución 000019 de 2020, from 2026) and the 220 (certificate of labor income and
withholdings), with each casilla's type, section, payee, the `formula` of a total
(`"+131+132-133"`), `nonnegative` on a total the instructions write as zero when it comes out
below zero and, for the 220, the `sources` columns of format 2276 it adds (in Go,
`TaxForm("350", "2026-07-01")`). The type says what a casilla holds; the 300's are `base` and
`base_debit` (the base the credit or debit lines were computed on), `credit`, `debit`, `manual`
(typed by the person), `penalty` and `total`.
The exógena catalogs follow the Resolución única 000227 de 2025 (Título 3) and its
modifications (000233 and 000237 de 2025, 000033 de 2026): `exogenous_formats` keys by
`"{format}-v{version}"` with the tax years each version applies to (in Go,
`ExogenousFormat("1001", 2026)` returns version 11); `exogenous_concepts` keys by the concept's
code, with `type` saying its format (1001, 1003, 1007, 1008 or 1009) and `valid_from`/`valid_to`
for the ones a later resolution adds or removes; `exogenous_thresholds` keeps the amounts in UVT
of the tax year (who must report and the cuantías menores of each format).
`exogenous_document_types` keys by the document type, and each format's `document_table` says
which of the two tables of art. 1.3.10.1 it uses (in Go, `ExogenousDocumentTypesOf(1)`).
The 235 countries of `countries` (keyed by its ISO code, as the invoice asks) each have their
`exogenous_code`, the DIAN's numeric code in the exógena (169 Colombia; in Go,
`ExogenousCountryOf("CO")`), taken with `exogenous_informant_entities` (format 2276) from the
DIAN's prevalidador.

Catalog values (codes, names, descriptions) are kept in the original Spanish used by
DIAN's own technical documentation, since that's the authoritative source — this
avoids introducing translation errors into regulatory reference data.

---

## How to use it

```bash
go get github.com/movaltech/dian-catalogs/v2
```

```go
import catalogs "github.com/movaltech/dian-catalogs/v2"

entry, ok := catalogs.Get(catalogs.Departments, "05") // {Code: "05", Name: "Antioquia", ...}
catalogs.IsValid(catalogs.DianTaxTypes, "01")          // true
catalogs.IsValidMunicipality("05001", "05")            // true — Medellín belongs to Antioquia
src, _ := catalogs.CatalogSource(catalogs.UnitMeasures) // {Document: "Anexo Técnico de Factura Electrónica de Venta V1.9, …", Reference: "tabla 13.3.6"}
version, _ := catalogs.Version()                        // "2.20.0"
```

`//go:embed` pulls in `catalogs/*.json` and `index.json`, and one generic loader, driven by
`index.json`, reads each catalog the first time it is used. Adding a catalog to `index.json`
needs no Go code change. See [`catalogs.go`](catalogs.go) for the full API (`Get`, `IsValid`,
`IsValidMunicipality`, `All`, `On`, `CatalogIDs`, `CatalogSource`, `Version`…).

Pin an exact version in `go.mod` and upgrade deliberately (see [Versioning](#versioning)).

---

## Versioning

Every release is a git tag (`v1.0.0`, `v1.0.1`, `v1.2.0`, ...), following
[Semantic Versioning](https://semver.org/spec/v2.0.0.html):

- **Minor** version bump — a catalog gains new entries (e.g. a new tax liability
  code, a new municipality code).
- **Patch** version bump — a correction to existing, incorrect data.

Consumers pin the version they use and upgrade deliberately, never automatically —
that way a catalog update never silently changes production behavior.

See [`CHANGELOG.md`](CHANGELOG.md) for the full history.

---

## Data accuracy

These catalogs were compiled from DIAN's electronic invoicing Technical Annex and
from public standard code lists (DANE, UN/ECE Rec. 20, ISO 4217, CIIU). This is a
compilation, not an official source: **before relying on a specific code in
production, verify it against the current Technical Annex or the corresponding
DIAN/DANE source.** Some entries include a note in their `description` when a value
was added from a secondary source and hasn't yet been cross-checked against the
primary document — treat those as provisional until verified.

Each catalog's source is recorded in `index.json` (`source`, and `CatalogSource` in Go).

If you find outdated or incorrect data, please open an issue or a pull request with
a reference to the official source.

---

## Testing

```bash
go test ./...
```

Cross-checks every catalog declared in `index.json` against its embedded file — same ID,
same file path, same row count — so a JSON file added or edited without updating
`index.json` (or vice versa) fails the build instead of silently drifting; checks that
`index.json`'s version is the CHANGELOG's latest release; plus targeted cases for each
catalog and for concurrent first use (run `go test -race ./...` where cgo is available).

---

## License

[MIT](LICENSE) for the contents of this repository (structure, code). The
cataloged data itself originates from public sources of the Colombian government
(DIAN, DANE) and public international standards (UN/ECE, ISO).
