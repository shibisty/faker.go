package faker

import "fmt"

// AddressGen is the address API of earlier faker.go versions.
//
// Deprecated: use f.Location (faker.js location).
type AddressGen struct{ f *Faker }

// City returns a city for the locale.
//
// Deprecated: use Location.City.
func (a *AddressGen) City() string { return a.f.Location.City() }

// Street returns a street with a building number.
//
// Deprecated: use Location.StreetAddress.
func (a *AddressGen) Street() string { return a.f.Location.StreetAddress() }

// Country returns a country name.
//
// Deprecated: use Location.Country.
func (a *AddressGen) Country() string { return a.f.Location.Country() }

// ZipCode returns a zip code in the locale format.
//
// Deprecated: use Location.ZipCode.
func (a *AddressGen) ZipCode() string { return a.f.Location.ZipCode() }

// FullAddress joins the street, city, country and zip code into one string.
//
// Deprecated: use Location.StreetAddress, Location.City, ... or
// Location.PostalAddress.
func (a *AddressGen) FullAddress() string {
	return fmt.Sprintf("%s, %s, %s %s", a.Street(), a.City(), a.Country(), a.ZipCode())
}
