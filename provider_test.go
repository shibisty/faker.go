package faker

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

type status string

func TestRegisterLocalAndGlobal(t *testing.T) {
	t.Cleanup(func() { Unregister("sku"); Unregister("status") })
	if err := Register("sku", func(f *Faker, args []string) (any, error) {
		prefix := "SKU"
		if len(args) > 0 {
			prefix = args[0]
		}
		return fmt.Sprintf("%s-%06d", prefix, f.IntRange(0, 999999)), nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := Register("status", func(f *Faker, _ []string) (any, error) {
		return PickOne(f, []string{"draft", "published"}), nil
	}); err != nil {
		t.Fatal(err)
	}

	type product struct {
		SKU    string `fake:"sku"`
		Code   string `fake:"sku:AB"`
		Status status `fake:"status"`
	}
	f := New(1)
	var p product
	if err := f.FillStruct(&p); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^SKU-\d{6}$`).MatchString(p.SKU) || !strings.HasPrefix(p.Code, "AB-") {
		t.Fatalf("sku: %+v", p)
	}
	if p.Status != "draft" && p.Status != "published" {
		t.Fatalf("status: %q", p.Status)
	}

	// Seeded reproducibility includes custom generators.
	var p2 product
	_ = New(1).FillStruct(&p2)
	if p != p2 {
		t.Fatalf("not reproducible: %+v vs %+v", p, p2)
	}

	// Local generator wins over the global one, and stays local.
	if err := f.Register("sku", func(*Faker, []string) (any, error) { return "LOCAL", nil }); err != nil {
		t.Fatal(err)
	}
	if v, _ := f.Generate("sku"); v != "LOCAL" {
		t.Fatalf("local: %v", v)
	}
	if v, _ := New(2).Generate("sku"); v == "LOCAL" {
		t.Fatal("local generator leaked")
	}
}

func TestRegisterErrors(t *testing.T) {
	gen := func(*Faker, []string) (any, error) { return "", nil }
	for _, name := range []string{"", "a:b", "a,b", "a b", "email", "fill", "-"} {
		if err := Register(name, gen); err == nil {
			t.Errorf("Register(%q) accepted", name)
		}
		if err := New(1).Register(name, gen); err == nil {
			t.Errorf("(*Faker).Register(%q) accepted", name)
		}
	}
	if err := Register("x", nil); err == nil {
		t.Error("nil generator accepted")
	}

	boom := errors.New("boom")
	f := New(1)
	_ = f.Register("boom", func(*Faker, []string) (any, error) { return nil, boom })
	_ = f.Register("nil", func(*Faker, []string) (any, error) { return nil, nil })
	_ = f.Register("num", func(*Faker, []string) (any, error) { return 5, nil })
	var a struct {
		X string `fake:"boom"`
	}
	if err := f.FillStruct(&a); !errors.Is(err, boom) {
		t.Fatalf("error not wrapped: %v", err)
	}
	var b struct {
		X string `fake:"nil"`
	}
	if err := f.FillStruct(&b); err == nil {
		t.Fatal("nil value accepted")
	}
	var c struct {
		X string `fake:"num"` // numbers are formatted for string fields
	}
	if err := f.FillStruct(&c); err != nil || c.X == "" {
		t.Fatalf("int into string: %q, %v", c.X, err)
	}
	if _, err := f.Generate("nope"); err == nil {
		t.Fatal("unknown generator")
	}
}

type fillAddress struct {
	City   string `fake:"city"`
	Street string `fake:"street"`
}

type fillTag struct {
	Name string `fake:"word"`
}

type fillUser struct {
	Name     string         `fake:"full_name"`
	Home     fillAddress    `fake:"fill"`
	Work     *fillAddress   `fake:"fill"`
	Skip     *fillAddress   // no tag: untouched
	Tags     []fillTag      `fake:"fill" fakesize:"2"`
	Refs     []*fillTag     `fake:"fill" fakesize:"1,4"`
	Words    []string       `fake:"word" fakesize:"5"`
	Scores   []int          `fake:"int:1,10"`
	Nick     *string        `fake:"username"`
	Born     *time.Time     `fake:"birthday:18,30"`
	Age      *int           `fake:"int:18,30"`
	Level    uint8          `fake:"int:1,9"`
	Pair     [2]string      `fake:"word"`
	Created  time.Time      `fake:"date_past"`
	Statuses []status       `fake:"word" fakesize:"0"`
	Groups   map[string]int // ignored
}

func TestFillNestedSlicesPointers(t *testing.T) {
	f := New(7)
	var u fillUser
	if err := f.FillStruct(&u); err != nil {
		t.Fatal(err)
	}
	if u.Home.City == "" || u.Home.Street == "" {
		t.Fatalf("Home: %+v", u.Home)
	}
	if u.Work == nil || u.Work.City == "" {
		t.Fatalf("Work: %+v", u.Work)
	}
	if u.Skip != nil {
		t.Fatal("untagged pointer allocated")
	}
	if len(u.Tags) != 2 || u.Tags[0].Name == "" {
		t.Fatalf("Tags: %+v", u.Tags)
	}
	if len(u.Refs) < 1 || len(u.Refs) > 4 || u.Refs[0] == nil || u.Refs[0].Name == "" {
		t.Fatalf("Refs: %+v", u.Refs)
	}
	if len(u.Words) != 5 || len(u.Scores) != DefaultSliceSize {
		t.Fatalf("Words %v Scores %v", u.Words, u.Scores)
	}
	for _, s := range u.Scores {
		if s < 1 || s > 10 {
			t.Fatalf("score %d", s)
		}
	}
	if u.Nick == nil || *u.Nick == "" || u.Born == nil || u.Born.IsZero() || u.Age == nil || *u.Age < 18 {
		t.Fatalf("pointers: %v %v %v", u.Nick, u.Born, u.Age)
	}
	if u.Level < 1 || u.Level > 9 || u.Pair[0] == "" || u.Pair[1] == "" || u.Created.IsZero() {
		t.Fatalf("misc: %+v", u)
	}
	if u.Statuses == nil || len(u.Statuses) != 0 {
		t.Fatalf("Statuses: %#v", u.Statuses)
	}

	// An existing pointer is filled in place.
	addr := &fillAddress{}
	v := struct {
		A *fillAddress `fake:"fill"`
	}{A: addr}
	if err := f.FillStruct(&v); err != nil || v.A != addr || addr.City == "" {
		t.Fatalf("in place: %v %+v", err, v.A)
	}
}

type node struct {
	Name string `fake:"word"`
	Next *node  `fake:"fill"`
	Kids []node `fake:"fill" fakesize:"1"`
}

func TestFillDepthLimit(t *testing.T) {
	var n node
	if err := New(1).FillStruct(&n); err != nil {
		t.Fatal(err)
	}
	depth := 0
	for p := &n; p != nil; p = p.Next {
		depth++
		if p.Name == "" {
			t.Fatal("unfilled node")
		}
	}
	if depth != MaxFillDepth+1 {
		t.Fatalf("depth %d", depth)
	}
}

func TestFillTagErrors(t *testing.T) {
	f := New(1)
	cases := []any{
		&struct {
			X string `fake:"fill"`
		}{},
		&struct {
			X []string `fake:"word" fakesize:"x"`
		}{},
		&struct {
			X []string `fake:"word" fakesize:"5,2"`
		}{},
		&struct {
			X []string `fake:"word" fakesize:"-1"`
		}{},
		&struct {
			X []int `fake:"nope"`
		}{},
		&struct {
			X uint `fake:"int:-5,-1"`
		}{},
		&struct {
			X *int `fake:"word"`
		}{},
	}
	for i, c := range cases {
		if err := f.FillStruct(c); err == nil {
			t.Errorf("case %d: no error", i)
		}
	}
}

func TestFillSliceWithNested(t *testing.T) {
	var users []fillUser
	if err := New(3).FillSlice(&users, 2); err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || users[1].Work == nil {
		t.Fatalf("%+v", users)
	}
}
