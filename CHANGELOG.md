# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.21.0] - 2026-12-31

### Added

- `uvt`: the UVT of 2027, $55.673 (Resolución DIAN 000045 del 23 de diciembre de 2026).
- `arl_rates`: the rates of 2027, the same as 2026's: Decreto 1772 de 1994 (art. 13) fixes them
  and no rule changed them for 2027.

## [2.20.0] - 2026-12-26

### Added

- `payroll_health_employee_rates`: the employee's health contribution by contribution base. 4%
  for any base until 2026; from 1 January 2027 the scale of the Ley 2646 de 2026 (art. 25, Ley
  100 art. 204): 4% up to 3 minimum wages, 4,5% above 3 up to 4, 5,5% up to 10, 6% up to 20 and
  6,5% above 20.
- `payroll_exemption`: the exemption of the employer's health, ICBF and SENA (art. 114-1 ET).
  Until 2026, below 10 minimum wages, all or nothing (`type` "under"); from 2027, up to 3 minimum
  wages (`type` "up_to"), and above them only the excess of the base over 3 pays, at the
  marginal rates of health 15%, ICBF 5% and SENA 3% (Ley 2646 de 2026 art. 23).

### Changed

- `payroll_withholding_table`, `payroll_withholding_limits` and the employee's health of
  `payroll_contribution_rates` are kept by period (`valid_from`, `valid_to`; pick them with
  `On`). The current rows end on 31 December 2026; from 1 January 2027 the Ley 2646 de 2026's:
  the art. 383 table from 65 UVT (0%, 9%, 19%, 28%, 33%, 35%, 37% and 39%; art. 53), the 25%
  exempt income up to 630 UVT a year (art. 47) and the 40% limit up to 1.180 UVT (art. 51). The
  limits carry their `concept`; the 2027 rows' codes end in "-2027-01-01". `health-employee`
  stays, with its period, for the payrolls up to 2026.

## [2.19.0] - 2026-12-25

### Added

- `smmlv` 2027: $1.927.746 (Decreto 1985 de 2026).
- `transport_allowance` 2027: $294.254 (Decreto 1986 de 2026).
- `tax_rates` `04-10.00` and `04-18.00`, the INC rates of the Ley 2646 de 2026 from 1 January
  2027: 10% for restaurants, cafeterias and bars (art. 512-7 ET, until now 8%) and the goods of
  art. 512-3 ET, and 18% for the goods of art. 512-4 ET and art. 512-20 ET (until now 16%). They
  are not yet in table 13.3.11 of the annex; `04-8.00` and `04-16.00` stay for the documents
  before 2027.

## [2.18.1] - 2026-12-19

### Fixed

- `payment_methods` 42 reads «Consignación bancaria», as in the annex's table 16.3.4.2
  (Resolución 000167 de 2021); it said «Consiganción bancaria».

## [2.18.0] - 2026-12-19

### Added

- `index.json` records where each catalog comes from: `source.document` (the annex, standard or
  rule, with its version) and `source.reference` (the table, article or field), taken from what
  the catalogs' descriptions and this changelog already said. In Go, `CatalogSource(id)` returns
  it as a `Source`. `item_standards`, `payment_methods`, `payment_terms`, `withholding_concepts`,
  `income_tax_rates`, `arl_rates`, `payroll_contribution_rates`, `payroll_withholding_limits` and
  `exogenous_thresholds` have none yet.
- `Version()`: the release of the catalogs and its date, from `index.json`.

### Changed

- The catalogs are read the first time each one is used, instead of all of them when the package
  is imported. `Get`, `IsValid`, `All` and the rest return the same; a program that uses a few
  catalogs no longer parses the 59.
- `All` sorts each catalog once and returns a copy of it, instead of sorting on every call.
  Changing the slice it returns does not change the catalog, as before.
- The repository serves Go only, through this package: the PHP conversion script
  (`scripts/csv_to_json.php`) is removed, and the README no longer describes reading the JSON
  from other languages or a CDN. The JSON files are unchanged.

### Fixed

- `index.json`'s `version` and `updated` said 2.14.0 of 2026-12-10; they follow the release
  again, and a test keeps them in step with this changelog.
- The README's `go get` and import lacked the module's `/v2`.

## [2.17.0] - 2026-12-15

### Added

- `social_security_entities`: the Fondo Nacional del Ahorro (`899999284`, its NIT without the
  check digit, since it has no PILA code: it takes severance, not pension), with the new `type`
  FCE (fondo de cesantías).
- `Entry.SeveranceName` (`severance_name`): on every fund that keeps severance, the name the PILA
  operators' severance upload file gives it, in upper case without accents: PROTECCION
  (230201), PORVENIR (230301), SKANDIA (230901 and 230904), COLFONDOS (231001) and FNA. The
  pension funds of the State (Colpensiones, Caxdac, Fonprecon) keep no severance and carry none.
- `SeveranceFunds()`: the funds a worker can choose for their severance, sorted by code.

## [2.16.0] - 2026-12-13

### Added

- `Entry.Short` (`short`): the abbreviation people know a code by, for labels, totals and PDFs,
  on every row of `dian_tax_types` ("ReteFuente" for 06, whose annex name stays "ReteRenta";
  "IVA", "INC", "INC Bolsas"…), `identification_types` ("CC", "CE", "TI", "NIT", "PEP", "PPT"…)
  and `dian_document_types` ("Factura", "Documento soporte", "Tiquete POS", "Nota crédito"…).
  `name` stays the annex's, the one an XML carries.

## [2.15.0] - 2026-12-11

### Added

- `tax_form_lines`: the **300** (declaración del impuesto sobre las ventas, IVA), from the DIAN's
  form prescribed by Resolución 000019 de 2020 and its instructions, in force from 2026: casillas
  27 to 93 with their section (`ingresos`, `importaciones`, `compras`, `generado`, `descontable`,
  `liquidacion`, `control`), their type (`base` and `base_debit`, the base the credit or debit
  lines were computed on; `credit`, `debit`, `manual`, `penalty`, `total`) and each total's
  `formula`. The anticipos of the Régimen Simple (casillas 1 to 6 and 100) are not listed. The
  temporary version of 2025 (Decreto 175 de 2025, casillas 104 to 107) is not covered.
- `Entry.Nonnegative` (`nonnegative`): a total the instructions write as zero when it comes out
  below zero; every total of the 300 has it ("si el resultado es negativo escriba cero").

## [2.14.0] - 2026-12-10

### Added

- `tax_form_lines`: the numbered casillas of the DIAN's forms, versioned by `valid_from`:
  - **350** (declaración mensual de retenciones en la fuente), from the DIAN's form of 2026
    (prescribed by Resolución 000031 de 2024) and its instructions: casillas 29 to 138, each with
    its type (`base`, `withholding`, `deduction`, `penalty`, `total`), its section (`renta`,
    `exterior`, `autorretencion`, `iva`, `timbre`, `total`), the payee of its column (`JURIDICA`
    or `NATURAL`) and, for the totals 130, 134, 136 and 138, the `formula` the instructions give.
    The second sheet (casillas 141 to 155, each payment abroad) is not listed: its totals are
    casillas 55 to 58 and 109 to 112.
  - **220** (certificado de ingresos y retenciones por rentas de trabajo y de pensiones,
    Resolución 000022 de 2024): casillas 36 to 60, with `sources`, the columns of format 2276
    each one adds, and casilla 52's formula.
- `TaxForm(form, date)`: the casillas of a form in force on a date, sorted.

## [2.13.0] - 2026-12-06

### Added

- `dian_document_types`: the nine electronic equivalent documents besides the POS ticket, from the
  Documento Equivalente Electrónico annex V1.0 (Resolución 000165 de 2023, table 16.3): cinema
  tickets (25), public show tickets (27), games of chance (30), land passenger transport tickets
  (35), tolls (40), statements of financial companies and funds (45), air passenger tickets (50),
  stock and commodity exchange operations (55) and public utilities (60).

### Changed

- `dian_document_types`: the adjustment notes 93 and 94 apply to any electronic equivalent
  document, not only the POS ticket (annex table 16.3).

## [2.12.0] - 2026-12-06

### Added

- `social_security_entities`: each family fund (`type` CCF) has `department_codes`, the
  departments it operates in, from the UGPP's list of family funds of 14 January 2026 (the
  Supersubsidio's report 2-2026-00387): an employer affiliates to a fund of the city where the
  salaries are earned (Ley 21 de 1982, art. 15). The four funds of Bogotá (Cafam, Colsubsidio,
  Compensar, Comfacundi) and Comcaja serve Bogotá D.C. and Cundinamarca. The list has the same 42
  funds as the catalog: 30 operating normally and 12 under the Supersubsidio's special measures
  (Comfacesar is listed in both). Guainía, Guaviare, Vaupés and Vichada have no fund of their own.
- `FamilyFundsIn(departmentCode)`: the family funds that operate in a department.

## [2.11.0] - 2026-12-04

### Added

- `banks`: the 41 banks and financial entities where a person or a company holds an account, keyed
  by their compensation code in CENIT (the Banco de la República's ACH), from its table of 3
  December 2026: 26 banks, 4 financial cooperatives, 1 financial corporation, 9 financing
  companies and 1 SEDPE. `type` says the kind (`bank`, `financial_cooperative`,
  `financial_corporation`, `financing_company`, `sedpe`), `valid_from` the date the ones that
  joined from 2025 start to operate (Nu Colombia, 6 January 2027), and the description names the
  entity's electronic deposit (Daviplata, Nequi, Dale…). Left out: the Banco de la República, the
  State's entities (DGCPTN, Fogafín, Deceval) and the PILA operators. Scotiabank Colpatria is
  Davibank (1019).

## [2.10.0] - 2026-12-02

### Added

- `labor_risk_activities`: the 1,104 activities of the Tabla de Clasificación de Actividades
  Económicas of the Sistema General de Riesgos Laborales (Decreto 768 de 2022), each with its
  7-digit code, its risk class (`risk_class`, I to V) and its CIIU (`concept`). Taken from the
  decree's scanned text and checked by the table's order and by each CIIU's subactivities going
  01, 02, 03…: a stray copy of row 2016101 at the table's head is left out; the rows read "7121"
  are CIIU 7721 (alquiler de equipo recreativo y deportivo); the class 5 rows the scan read as "S"
  are kept; and rows 2012102, 2014502, 2016201, 3279002 and 5052003, broken in the scan, are
  restored. The descriptions come from a clean transcription of the decree's table, which gave the
  same 1,104 codes. Fifteen codes use the CIIU the decree took before
  DANE split them (1030, 3210, 6514, 7110, 8890), not those of `ciiu_codes`.
- The PILA's tables of Anexo Técnico 2 of Resolución 2388 de 2016 (version 30, 24 July 2026):
  `pila_contributor_types` (tipo de cotizante, 51), `pila_contributor_subtypes` (11),
  `pila_contributor_classes` (A, B, C, D, I) and `pila_contributor_kinds` (tipo de aportante, 17).

## [2.9.0] - 2026-12-02

### Added

- `withholding_rates`: `indemnizacion_laboral-natural`, the withholding on a labor indemnity
  (Estatuto Tributario art. 401-3): 20% when the worker earns more than 204 UVT a month. For this
  concept `min_base_uvt` is the worker's monthly labor income, not the payment's base; the
  payroll's final settlement applies it, not purchases nor payments.

## [2.8.0] - 2026-12-02

### Added

- `labor_indemnity`: the days of salary of the indemnity for a contract ended without just
  cause (CST art. 64, as Ley 789 de 2002 left it): under 10 minimum wages, 30 days for the first
  year of an indefinite contract and 20 for each further one; from 10, 20 and 15; at least 15
  for a work contract. A new `Entry` field, `Days`, carries them.

## [2.7.0] - 2026-12-01

### Added

- `countries` grows from 51 to 235 countries, the ones of the DIAN's table of the exógena
  (Prevalidador Tributario Informantes AG2025, table D_2_107) that have an ISO 3166-1 code, and
  says each one's code in the exógena, the DIAN's numeric one (169 Colombia), in the new `Entry`
  field `ExogenousCode`; `ExogenousCountryOf(iso)` returns it. The key stays the ISO code the
  invoice uses, and the 51 countries keep their names. Left out, without an ISO code: the
  Antillas Holandesas, Yugoslavia, the Panama Canal Zone and the Neutral Zone (gone), the
  Channel Islands, Canton and Enderbury, Johnston, Midway and the British Antarctic Territory
  (parts of another country), the European Community and "no declarados", and two repeated
  entries (001 Niue, 286 Gaza y Jericó).
- `exogenous_informant_entities`: the 8 kinds of informant of format 2276 ("1" Informante
  general), from the same prevalidador (table DEntidadInfor).

## [2.6.1] - 2026-11-29

### Added

- `exogenous_document_types`: the third party's document types of the exógena (Resolución
  000227 de 2025, art. 1.3.10.1), with `type` listing the tables a type belongs to: 43 (cuantías
  menores and foreign third parties without a tax number) is only in table 1.
- `exogenous_formats` says each format's table in the new `Entry` field `DocumentTable` (1001,
  1005, 1006, 1007, 1008 and 1009 use table 1; 1003 and 2276 table 2), and
  `ExogenousDocumentTypesOf(table)` returns its types.

### Fixed

- `identification_types`: 47 is the PEP (Permiso Especial de Permanencia) and 50 the NIT de
  otro país, as the DIAN technical annexes' table reads (factura electrónica 1.9, documento
  soporte, documento equivalente electrónico); 47 was named "NIT de otro país" and 50 "NIT de la
  DIAN".

## [2.6.0] - 2026-11-29

### Added

- The información exógena (Resolución única 000227 de 2025, Título 3, with the modifications of
  the Resoluciones 000233 and 000237 de 2025 and 000033 de 2026):
  - `exogenous_formats`: formats 1001, 1003, 1005, 1006, 1007, 1008, 1009 and 2276 by version
    and the tax years each applies to (1001 v10 for 2025 and v11 from 2026, 1005 v8 and v9,
    2276 v4 until 2026 and v5 from 2027), with the `Entry` field `Version` and
    `ExogenousFormat(format, year)`.
  - `exogenous_concepts`: the concepts of formats 1001 (85), 1003 (15), 1007 (20), 1008 (4) and
    1009 (15) with their official text, `type` saying the format, and the tax years of the ones
    a later resolution adds or removes (5101 from 2026, 5106 from 2027, 4020 and 4021 from 2025).
  - `exogenous_thresholds`: who must report (2,400 UVT of gross income) and the cuantías menores
    of each format (3 UVT in 1001, 12 UVT in 1008 and 1009, the unidentified buyer in 1006 and
    1007), in `MinBaseUVT`.

## [2.5.0] - 2026-11-29

### Added

- `payroll_withholding_limits`: the limits of the reliefs of the withholding on labor income,
  the 25% exempt income up to 790 UVT a year (art. 206 num. 10 ET) and every relief together up
  to 40% of the net income and 1,340 UVT a year (art. 336 ET), with the `Entry` field `CapUVT`.
- `social_security_entities`: the administrators by PILA code, from the UGPP's list of 2024: 8
  pension funds (AFP), 10 ARL, 42 family funds (CCF) and 27 EPS, with `Type` saying which.

## [2.4.0] - 2026-11-29

### Added

- The electronic payroll annex V1.0's tables (Resolución 000013 de 2021): `payroll_periods`
  (5.5.1), `contract_types` (5.5.2), `worker_types` (5.5.3), `worker_subtypes` (5.5.4),
  `overtime_types` (5.5.5, with the table's Porcentaje that rule NIE077 requires in the XML),
  `disability_types` (5.5.6), `payroll_xml_types` (5.5.7) and `payroll_note_types` (5.5.8).
- `transport_allowance`: the monthly auxilio de transporte from 2019 to 2026, with its decree.
- `overtime_rates`: the overtime, night, Sunday and holiday surcharges paid by law, by period:
  the Sunday surcharge goes from 75% to 80% on 1 July 2025, 90% on 1 July 2026 and 100% on
  1 July 2027 (Ley 2466 de 2025, art. 14), and the combined ones add it to the overtime one.
- `working_time`: the maximum week (48 to 42 hours, Ley 2101 de 2021) and the hours night work
  starts and ends (19:00 from 25 December 2025, Ley 2466 de 2025), by period.
- `payroll_withholding_table`: the withholding table on labor income of art. 383 ET, in UVT.
- `solidarity_fund_rates`: the Fondo de Solidaridad Pensional scales (Ley 797 de 2003).
- `payroll_contribution_rates`: health, pension, family fund, ICBF and SENA rates.
- `Entry` fields `FromUVT`, `ToUVT`, `PlusUVT`, `FromSMMLV`, `ToSMMLV` and `Hours`, and
  `On(catalogID, date)`, the rows of any catalog in force on a date.

### Fixed

- `smmlv` 2026 is $1.750.905 (Decreto 1469 de 2025, kept by the transitory Decreto 0159 de
  2026), not $1.500.000.

## [2.3.0] - 2026-11-29

### Added

- `holidays`: Colombia's public holidays from 2024 to 2035 (Ley 51 de 1983), one row per date,
  with the holiday's name, how its date is set (fixed, moved to the next Monday, or by Easter)
  and its year. When two fall on the same Monday (30 June 2025, 1 July 2030) the row carries
  both names. For counting business days, such as the three a buyer has to claim an invoice
  (Decreto 1074 de 2015, art. 2.2.2.53.4). A test recomputes every year from the law.

## [2.2.0] - 2026-11-29

### Added

- `event_types`: the events of an electronic document, DIAN table 13.1.6 (Anexo Técnico FE
  V1.9): DIAN's 02 and 04 and the RADIAN events 030 to 034, with who registers each one
  (table 13.3.1). The annex writes event 032 three ways (table 13.1.6, its section title and
  field AAH04); the catalog keeps the table's and its description says so, until a send in
  habilitación shows which one DIAN accepts.
- `claim_reasons`: the reasons of the Reclamo event (031), DIAN table 13.3.12, with code 03's
  double space as in DIAN's text.

## [2.1.0] - 2026-11-29

### Added

- `withholding_rates`: the rates of retención en la fuente (renta) and ReteIVA by concept
  (compras, servicios, honorarios, arrendamientos, transporte, hoteles y restaurantes, aseo y
  vigilancia, servicios temporales, construcción, tarjetas, combustibles, rendimientos
  financieros, agrícolas, café), by payee (declarante or not, persona jurídica or natural) and
  by period in force, with the articles of law each comes from. It follows Decreto 572 de 2025:
  its bases from 1 June 2025, the old ones again from 8 May to 30 June 2026 while the Consejo
  de Estado suspended it, and its bases again from 1 July 2026.
- `Entry.Concept`, `Payee`, `AnnualOverUVT`, `ValidFrom`, `ValidTo` and `Source`;
  `Entry.InForce` and `WithholdingRatesOn`, the rows in force on a date.

### Deprecated

- `withholding_concepts`: it mixes the declarante with the persona jurídica, keeps the bases
  before Decreto 572 de 2025, and carries PUC accounts and reference ReteICA rates that are not
  DIAN's tables. Use `withholding_rates`; it is removed in v3.

## [2.0.0] - 2026-11-28

### Removed

- The PUC (Plan Único de Cuentas): `puc.json`, its entry in `index.json`, the `PUC` constant
  and the PUC-only fields of `Entry` (`ParentCode`, `Level`, `Category`, `IsPosting`,
  `IsActive`). The chart of accounts now lives with the accounting engine, in
  `github.com/movaltech/accounting`; this repository keeps DIAN's tables and the tax and
  labor values. `withholding_concepts` keeps its PUC account codes as plain codes.

### Changed

- The module path is `github.com/movaltech/dian-catalogs/v2`, as Go requires for a major
  version: importers change `github.com/movaltech/dian-catalogs` to `.../v2`.

## [1.9.2] - 2026-11-26

### Fixed

- `dian_tax_types` follows table 16.5.2 of the Documento Equivalente annex V1.0 (the same
  tributes table as the invoice's), whose "Nombre" DIAN validates in `cac:TaxScheme/cbc:Name`
  (rule DEAS17): 06 is "ReteRenta" (was "ReteFuente"), 08 is "IC Porcentual", the departmental
  percentage consumption tax (was "ReteCREE", a repealed tax), and every description is the
  annex's. `ZZ` keeps "No aplica", how a party's tax scheme reports it.

### Added

- `dian_tax_types` 30 "IC Datos", 32 "ICL", 33 "INPP" and 36 "ADV", missing from the table.

## [1.9.1] - 2026-11-26

### Fixed

- `dian_tax_types` 22 is named "INC Bolsas", the "Nombre" column of table 16.5.2 of the
  Documento Equivalente annex V1.0, instead of "Bolsas". DIAN validates `cac:TaxScheme/cbc:Name`
  against that column (rule DEAS17) and rejected a POS ticket with plastic bags named "Bolsas"
  (DEAS01a, DEAS01b).

## [1.9.0] - 2026-11-25

### Added

- `plastic_bag_tax` (3 years): the tax per bag of the national consumption tax on plastic bags
  (`dian_tax_types` "22", art. 512-15 E.T.), keyed by year like `uvt`: 2024 $66, 2025 $70 and
  2026 $73 (`value_cents` 7300), certified by Circular DIAN 000005 de 2025, in force from
  1 January 2026. DIAN certifies each next year in December.

## [1.8.0] - 2026-11-24

### Added

- `uvt` 2026: $52.374 (`value_cents` 5237400), fixed by Resolución DIAN 000238 de 2025, in force
  from 1 January 2026.

## [1.7.0] - 2026-11-24

### Added

- `equivalent_document_note_concepts` (5 codes): the correction concepts of the adjustment notes
  to the Documento Equivalente Electrónico (POS ticket and the other equivalent documents),
  credit and debit alike, table 16.6 of the equivalent document annex V1.0 (Resolución 000165
  de 2023), `cac:DiscrepancyResponse/cbc:ResponseCode`. Its `cbc:Description` is free text of
  20 to 5000 characters (rules NABF04 and NADBF04).

## [1.6.0] - 2026-11-22

### Added

- `adjustment_note_concepts` (5 codes): the correction concepts of the adjustment note to the
  support document (nota de ajuste al documento soporte), table 16.2.4 of the support document
  annex V1.1 (Resolución 000167 de 2021), `cac:DiscrepancyResponse/cbc:ResponseCode`. Its
  `cbc:Description` is free text of 20 to 5000 characters (rule NSBF04), not the code's name.

## [1.5.1] - 2026-11-20

### Fixed

- `liability_codes`: `R-99-PN` is named "No aplica – Otros", the text of DIAN table 13.2.6.1,
  instead of "No aplica (persona natural)": the table's note applies it to legal persons,
  natural persons and final consumers alike. `R-99-PJ` and `O-49` now say they are not in
  that table; DIAN habilitacion answers notice FAK26 for a receiver with `R-99-PJ`.

## [1.5.0] - 2026-11-19

### Added

- `tax_rates`: the percent rates DIAN table 13.3.11 allows in `cbc:Percent`, copied from the
  Excel file of the Caja de Herramientas FE V1.9 (2026 edition), for IVA (`01`: 0, 5, 16, 19),
  INC (`04`: 2, 4, 8, 16), ReteIVA (`05`: 15, 100) and ReteRenta (`06`, 14 rates). The code
  is `{tax}-{rate}` with the rate at 2 decimals, e.g. `01-19.00`; the description lists the
  table's concepts for each rate. Taxes with nominal values (INPP, IBUA, ICL) are left out.

## [1.4.0] - 2026-11-19

### Added

- `allowance_charge_codes`: the discount and charge codes of DIAN table 13.3.8
  (`cac:AllowanceCharge/cbc:AllowanceChargeReasonCode`), copied from the Excel file of the Caja
  de Herramientas FE V1.9 (2026 edition): `00` and `01` discounts, `02` and `03` charges. The
  footnote markers of the official names were dropped.

## [1.3.1] - 2026-11-19

### Fixed

- `credit_note_concepts`: code `3` is "Rebaja  o descuento parcial o total", with the double
  space of DIAN's official table. Release 1.3.0 reduced it to one space, and DIAN habilitacion
  accepts such a note with notice CBF04 ("La Descripción informada no se encuentra en la
  lista"); with the double space it accepts it without notices. Every other concept of both
  catalogs was sent to DIAN habilitacion and accepted without notices.

## [1.3.0] - 2026-11-19

### Added

- `credit_note_concepts` (6 codes) and `debit_note_concepts` (4 codes): the correction
  concepts of DIAN tables 13.2.4 and 13.2.5 (`cac:DiscrepancyResponse/cbc:ResponseCode`),
  copied from the Excel files of the Caja de Herramientas FE V1.9 (2026 edition). DIAN rejects
  a note whose `cbc:Description` does not match its code (rule CBF04), accents included, so
  consumers should send `name` as is. Trailing spaces of the official file were trimmed and
  the double space in credit note concept 3 ("Rebaja  o descuento") was reduced to one.

### Fixed

- `tax_regimes`: code `49` is named "No responsable de IVA" (the pair of `48`) and its
  description covers its use in sales invoices and their notes, with R-99-PN, besides the
  support document. It used to say only "no obligado a facturar".
- `index.json` reported version 1.2.0 in release 1.2.1.
- A `.gitattributes` keeps LF line endings on every platform; CRLF checkouts on Windows broke
  `gofmt` and the golden comparisons.

## [1.2.1] - 2026-11-19

### Fixed

- `tax_regimes`: add code `48` (Responsable de IVA), the @listName of `cbc:TaxLevelCode` that
  DIAN's own sample invoices in the 2026 Caja de Herramientas FE V1.9 use together with `O-13`,
  paired with `49`. The catalog had `49` but not `48`, so a consumer validating against it
  rejected the most common value. Entries are now sorted by code (`49` came before `02`).

## [1.2.0] - 2026-09-20

### Added

- `puc`: Colombia's Plan Único de Cuentas (Decreto 2650 de 1993), 2503 accounts, 4 levels
  deep -- reference data for an application to seed a COMPANY's own chart of accounts from,
  not a table meant to be duplicated as-is into every company nor pointed at directly by a
  ledger's foreign keys. `Entry` gains `ParentCode` (this catalog's own parent-relation field,
  separate from `DepartmentCode`), `Level` (1-4), `Category` (Activo, Pasivo, Patrimonio,
  Ingreso, Gasto, Costo, Costo de Producción, Cuenta de Orden Deudora/Acreedora), `IsPosting`
  (false for a grouping/header account that must never receive a posting directly) and
  `IsActive`.
- Five catalogs of Colombian tax/labor values set by law rather than by DIAN's electronic
  invoicing Anexo Técnico, ported from an ERP's own accounting/payroll seed data so every
  consumer shares one source instead of each copying it by hand:
  - `withholding_concepts`: 19 retención en la fuente / ReteIVA / ReteICA concepts (rate,
    minimum base in UVT, PUC accounts). `code` is compound,
    `"{concepto}-{JURIDICA|NATURAL|BOTH}"` (e.g. `"01-JURIDICA"`, `"04-BOTH"`), since some
    concepts have a different rate for a declarante (JURIDICA) than a no-declarante
    (NATURAL) and others share one rate for both.
  - `uvt`: Unidad de Valor Tributario by year, 2020-2025.
  - `income_tax_rates`: general corporate income tax rate by year, 2019-2026.
  - `arl_rates`: occupational-risk (ARL) contribution rate by risk class (I-V) and year,
    2024-2026.
  - `smmlv`: Salario Mínimo Mensual Legal Vigente by year, 2019-2026.

  `Entry` gains `Year`, `RateBp`, `MinBaseUVT`, `AccountPayable`, `AccountReceivable`,
  `ApplicableTo`, `RiskClass`, `ValueCents` and `Type` -- all `omitempty`, populated only by
  these five catalogs, the same "not every catalog fills every field" convention
  `DepartmentCode`/`Symbol`/`AgencyID` already established.
- Go binding (`package catalogs`, `go get github.com/movaltech/dian-catalogs`): embeds
  `index.json` and `catalogs/*.json` via `go:embed` and exposes a single generic loader
  (`Get`, `IsValid`, `IsValidMunicipality`, `All`, `CatalogIDs`) driven entirely by
  `index.json`, so it never needs a struct-per-catalog or code changes when a catalog is
  added. The JSON files remain the canonical, language-agnostic source; this is purely an
  additive Go convenience layer.

### Fixed

- `ciiu_codes`: removed a duplicate `9900` entry (the CSV source had it twice, with slightly
  different descriptions — kept the one noting "este sí pertenece a la Sección U"). `rows` in
  `index.json` corrected from 508 to 507.

## [1.0.0] - 2026-09-16

### Added

- Initial set of 14 catalogs: countries, currencies, departments, municipalities, DIAN
  document types, DIAN tax types, identification types, item standards, liability codes,
  payment methods, payment terms, tax regimes, unit measures, and CIIU codes.
- `identification_types`: code `48` "PPT" (Permiso por Protección Temporal), introduced by
  Resolución DIAN 000165 de 2023, in force with Anexo Técnico 1.9 since 2024-05-01.
- `dian_document_types`: codes `20` (Documento Equivalente Electrónico / POS), `93` and `94`
  (its debit/credit adjustment notes).
- `dian_tax_types`: codes `34` (IBUA) and `35` (ICUI), from Ley 2277 de 2022. Found via
  secondary sources, not yet verified against the official Anexo Técnico text — flagged as
  such in their `description` until confirmed.
- `index.json` manifest listing every catalog file and row count.
- `scripts/csv_to_json.php` conversion tool.

[1.5.1]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.5.1
[1.5.0]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.5.0
[1.4.0]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.4.0
[1.3.1]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.3.1
[1.3.0]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.3.0
[1.2.1]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.2.1
[1.2.0]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.2.0
[1.0.0]: https://github.com/movaltech/dian-catalogs/releases/tag/v1.0.0
