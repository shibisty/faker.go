// faker.go extension (extensions/README.md): finance.vatNumber is not in faker.js 10.6.0.
// Exported by scripts/locales/export.sh from faker.js 8d7e0f2e; the export of 10.6.0
// leaves this file alone.

package faker

// vatNumberFormats are the patterns of faker.js finance.vatNumber.
var vatNumberFormats = []vatFormat{
	{"AT", []string{"ATU[0-9]{8}"}},
	{"BE", []string{"BE[01][0-9]{9}"}},
	{"BG", []string{"BG[0-9]{9,10}"}},
	{"CY", []string{"CY[0134569][0-9]{7}[A-Z]"}},
	{"CZ", []string{"CZ[0-9]{8,10}"}},
	{"DE", []string{"DE[0-9]{9}"}},
	{"DK", []string{"DK[0-9]{8}"}},
	{"EE", []string{"EE[0-9]{9}"}},
	{"EL", []string{"EL[0-9]{9}"}},
	{"ES", []string{"ES[ABCDEFGHJUV][0-9]{7}[0-9]", "ES[NPQRSW][0-9]{7}[A-J]"}},
	{"FI", []string{"FI[0-9]{8}"}},
	{"FR", []string{"FR[0-9ABCDEFGHJKLMNPQRSTUVWXYZ]{2}[0-9]{9}"}},
	{"GR", []string{"EL[0-9]{9}"}},
	{"HR", []string{"HR[0-9]{11}"}},
	{"HU", []string{"HU[0-9]{8}"}},
	{"IE", []string{"IE[0-9]{7}[A-W]W{0,1}"}},
	{"IT", []string{"IT[0-9]{11}"}},
	{"LT", []string{"LT[0-9]{7}1[0-9]"}},
	{"LU", []string{"LU[0-9]{8}"}},
	{"LV", []string{"LV[0-9]{11}"}},
	{"MT", []string{"MT[0-9]{8}"}},
	{"NL", []string{"NL[0-9]{9}B0[1-9]", "NL[0-9]{9}B[1-9][0-9]"}},
	{"PL", []string{"PL[0-9]{10}"}},
	{"PT", []string{"PT[1-9][0-9]{8}"}},
	{"RO", []string{"RO[1-9][0-9]{1,9}"}},
	{"SE", []string{"SE[0-9]{10}01"}},
	{"SI", []string{"SI[1-9][0-9]{7}"}},
	{"SK", []string{"SK[0-9]{10}"}},
}

// vatNumberCountryCodes are the countries finance.vatNumber picks from.
var vatNumberCountryCodes = []string{"AT", "BE", "BG", "CY", "CZ", "DE", "DK", "EE", "EL", "ES", "FI", "FR", "HR", "HU", "IE", "IT", "LT", "LU", "LV", "MT", "NL", "PL", "PT", "RO", "SE", "SI", "SK"}
