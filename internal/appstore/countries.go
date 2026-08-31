package appstore

import "strings"

// StorefrontNames maps ISO 3166-1 alpha-2 storefront codes to display names.
// Apple operates ~175 storefronts; the table below covers the full set of
// currently supported storefronts. Unknown codes are still accepted by the
// client (Apple is authoritative) — this map only enriches display output.
var StorefrontNames = map[string]string{
	"dz": "Algeria", "ao": "Angola", "ai": "Anguilla", "ag": "Antigua and Barbuda",
	"ar": "Argentina", "am": "Armenia", "au": "Australia", "at": "Austria",
	"az": "Azerbaijan", "bs": "Bahamas", "bh": "Bahrain", "bd": "Bangladesh",
	"bb": "Barbados", "by": "Belarus", "be": "Belgium", "bz": "Belize",
	"bj": "Benin", "bm": "Bermuda", "bt": "Bhutan", "bo": "Bolivia",
	"ba": "Bosnia and Herzegovina", "bw": "Botswana", "br": "Brazil",
	"vg": "British Virgin Islands", "bn": "Brunei", "bg": "Bulgaria",
	"bf": "Burkina Faso", "kh": "Cambodia", "cm": "Cameroon", "ca": "Canada",
	"cv": "Cape Verde", "ky": "Cayman Islands", "td": "Chad", "cl": "Chile",
	"cn": "China Mainland", "co": "Colombia", "cr": "Costa Rica",
	"hr": "Croatia", "cy": "Cyprus", "cz": "Czechia", "dk": "Denmark",
	"dm": "Dominica", "do": "Dominican Republic", "ec": "Ecuador",
	"eg": "Egypt", "sv": "El Salvador", "ee": "Estonia", "sz": "Eswatini",
	"fj": "Fiji", "fi": "Finland", "fr": "France", "ga": "Gabon",
	"gm": "Gambia", "ge": "Georgia", "de": "Germany", "gh": "Ghana",
	"gr": "Greece", "gd": "Grenada", "gt": "Guatemala", "gw": "Guinea-Bissau",
	"gy": "Guyana", "hn": "Honduras", "hk": "Hong Kong", "hu": "Hungary",
	"is": "Iceland", "in": "India", "id": "Indonesia", "ie": "Ireland",
	"il": "Israel", "it": "Italy", "ci": "Côte d'Ivoire", "jm": "Jamaica",
	"jp": "Japan", "jo": "Jordan", "kz": "Kazakhstan", "ke": "Kenya",
	"kr": "South Korea", "kw": "Kuwait", "kg": "Kyrgyzstan", "la": "Laos",
	"lv": "Latvia", "lb": "Lebanon", "lr": "Liberia", "ly": "Libya",
	"lt": "Lithuania", "lu": "Luxembourg", "mo": "Macao", "mg": "Madagascar",
	"mw": "Malawi", "my": "Malaysia", "mv": "Maldives", "ml": "Mali",
	"mt": "Malta", "mr": "Mauritania", "mu": "Mauritius", "mx": "Mexico",
	"fm": "Micronesia", "md": "Moldova", "mn": "Mongolia", "me": "Montenegro",
	"ms": "Montserrat", "ma": "Morocco", "mz": "Mozambique", "mm": "Myanmar",
	"na": "Namibia", "np": "Nepal", "nl": "Netherlands", "nz": "New Zealand",
	"ni": "Nicaragua", "ne": "Niger", "ng": "Nigeria", "mk": "North Macedonia",
	"no": "Norway", "om": "Oman", "pk": "Pakistan", "pw": "Palau",
	"pa": "Panama", "pg": "Papua New Guinea", "py": "Paraguay", "pe": "Peru",
	"ph": "Philippines", "pl": "Poland", "pt": "Portugal", "qa": "Qatar",
	"cg": "Republic of the Congo", "ro": "Romania", "ru": "Russia",
	"rw": "Rwanda", "sa": "Saudi Arabia", "sn": "Senegal", "rs": "Serbia",
	"sc": "Seychelles", "sl": "Sierra Leone", "sg": "Singapore",
	"sk": "Slovakia", "si": "Slovenia", "sb": "Solomon Islands",
	"za": "South Africa", "es": "Spain", "lk": "Sri Lanka", "kn": "St. Kitts",
	"lc": "St. Lucia", "vc": "St. Vincent", "sr": "Suriname", "se": "Sweden",
	"ch": "Switzerland", "tw": "Taiwan", "tj": "Tajikistan", "tz": "Tanzania",
	"th": "Thailand", "to": "Tonga", "tt": "Trinidad and Tobago",
	"tn": "Tunisia", "tr": "Türkiye", "tm": "Turkmenistan", "tc": "Turks and Caicos",
	"ug": "Uganda", "ua": "Ukraine", "ae": "United Arab Emirates",
	"gb": "United Kingdom", "us": "United States", "uy": "Uruguay",
	"uz": "Uzbekistan", "vu": "Vanuatu", "ve": "Venezuela", "vn": "Vietnam",
	"ye": "Yemen", "zm": "Zambia", "zw": "Zimbabwe",
}

// NormalizeCountry lower-cases and trims a storefront code. Empty input yields
// the provided fallback.
func NormalizeCountry(code, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	if c == "" {
		return strings.ToLower(strings.TrimSpace(fallback))
	}
	return c
}

// StorefrontName returns the human name for a code, or the upper-cased code
// itself when it is not in the table.
func StorefrontName(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	if name, ok := StorefrontNames[c]; ok {
		return name
	}
	return strings.ToUpper(c)
}

// ValidEntity reports whether e is a supported software entity.
func ValidEntity(e string) bool {
	switch e {
	case "software", "iPadSoftware", "macSoftware":
		return true
	}
	return false
}
