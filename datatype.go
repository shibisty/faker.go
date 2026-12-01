package faker

// DatatypeModule is faker.datatype.
type DatatypeModule struct{ f *Faker }

// Boolean returns true or false. An optional probability in [0, 1] sets the
// chance of true (default 0.5), as datatype.boolean({ probability }).
func (d *DatatypeModule) Boolean(probability ...float64) bool {
	p := 0.5
	if len(probability) > 0 {
		p = probability[0]
	}
	if p <= 0 {
		return false
	}
	if p >= 1 {
		return true
	}
	return d.f.Number.floatRaw(0, 1, nil, 0, nil) < p
}
