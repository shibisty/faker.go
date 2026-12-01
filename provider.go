package faker

import (
	"fmt"
	"strings"
	"sync"
)

// Generator produces a value for a `fake` tag. args are the comma-separated
// arguments after the colon: `fake:"sku:ABC,6"` calls the "sku" generator
// with []string{"ABC", "6"}. The value is assigned to the field the same way
// built-in values are (it must be assignable or of the same kind, e.g. a
// string for a `type Status string` field).
//
// A generator should draw its randomness from f (f.IntRange, PickOne, ...)
// so that seeded fakers stay reproducible.
type Generator func(f *Faker, args []string) (any, error)

// builtinNames are the generator names of the generate switch, plus the
// reserved tag words. They cannot be registered.
var builtinNames = map[string]bool{
	"first_name": true, "last_name": true, "full_name": true, "username": true, "phone": true,
	"email": true, "url": true, "ipv4": true, "password": true,
	"city": true, "street": true, "country": true, "zip_code": true, "address": true,
	"company": true, "job_title": true,
	"word": true, "words": true, "sentence": true, "sentences": true, "paragraph": true, "paragraphs": true,
	"bool": true, "uuid": true, "int": true, "float": true,
	"date_past": true, "date_future": true, "birthday": true,
	"fill": true, "-": true,
}

var (
	globalMu   sync.RWMutex
	globalGens = map[string]Generator{}
)

func checkGeneratorName(name string, g Generator) error {
	switch {
	case g == nil:
		return fmt.Errorf("faker: Register(%q): nil generator", name)
	case name == "" || strings.ContainsAny(name, ":, \t"):
		return fmt.Errorf("faker: Register(%q): invalid name (must be non-empty, without ':', ',' or spaces)", name)
	case builtinNames[name]:
		return fmt.Errorf("faker: Register(%q): built-in generators cannot be overridden", name)
	case strings.Contains(name, "."):
		return fmt.Errorf("faker: Register(%q): names with a dot are reserved for faker.js methods", name)
	}
	return nil
}

// Register adds a generator available to every Faker under name. Register a
// name again to replace it. Built-in names are refused. A generator
// registered on a Faker with (*Faker).Register takes precedence.
//
//	faker.Register("sku", func(f *faker.Faker, args []string) (any, error) {
//	    return fmt.Sprintf("SKU-%06d", f.IntRange(0, 999999)), nil
//	})
//
//	type Product struct {
//	    SKU string `fake:"sku"`
//	}
func Register(name string, g Generator) error {
	if err := checkGeneratorName(name, g); err != nil {
		return err
	}
	globalMu.Lock()
	defer globalMu.Unlock()
	globalGens[name] = g
	return nil
}

// Unregister removes a generator added with Register (mainly for tests).
func Unregister(name string) {
	globalMu.Lock()
	defer globalMu.Unlock()
	delete(globalGens, name)
}

// Register adds a generator available to this Faker only. It takes
// precedence over a package-level generator of the same name.
func (f *Faker) Register(name string, g Generator) error {
	if err := checkGeneratorName(name, g); err != nil {
		return err
	}
	f.gensMu.Lock()
	defer f.gensMu.Unlock()
	if f.gens == nil {
		f.gens = map[string]Generator{}
	}
	f.gens[name] = g
	return nil
}

func (f *Faker) lookupGenerator(name string) (Generator, bool) {
	f.gensMu.RLock()
	g, ok := f.gens[name]
	f.gensMu.RUnlock()
	if ok {
		return g, true
	}
	globalMu.RLock()
	defer globalMu.RUnlock()
	g, ok = globalGens[name]
	return g, ok
}

// Generate returns the value of one tag expression, built-in or registered,
// e.g. f.Generate("int:1,10") or f.Generate("sku").
func (f *Faker) Generate(tag string) (any, error) {
	return f.generate(tag)
}
