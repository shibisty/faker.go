package faker_test

import (
	"fmt"
	"time"

	"faker"
	_ "faker/locales/uk" // registers the Ukrainian locale
)

// The same seed gives the same values as faker.seed(42) in faker.js.
func ExampleNew() {
	f := faker.New(42)
	fmt.Println(f.Person.FullName())
	fmt.Println(f.Internet.Email())
	fmt.Println(f.Location.City())
	fmt.Println(f.Company.Name())
	// Output:
	// Nikita Crist
	// Moises.Sipes-Effertz18@gmail.com
	// Lolaville
	// Schaden - Medhurst
}

func ExampleFaker_Locale() {
	f := faker.New(1)
	f.Locale = "uk"
	fmt.Println(f.Person.FullName())
	fmt.Println(f.Location.City())
	// Output:
	// Оксана Гриневська
	// Донецьк
}

func ExampleHelpersModule_Fake() {
	f := faker.New(42)
	fmt.Println(f.Helpers.Fake(`Order #{{string.numeric(6)}}: {{number.int({"min": 1, "max": 9})}} items`))
	// Output: Order #397511: 1 items
}

// A seeder: users with unique emails, each with orders.
func ExampleFaker_FillSlice() {
	type Order struct {
		ID     string    `fake:"string.uuid"`
		Status string    `fake:"helpers.arrayElement:[new,paid,shipped]"`
		Total  float64   `fake:"commerce.price:min=5,max=500"`
		Placed time.Time `fake:"date.past:years=1"`
	}
	type User struct {
		ID     int64   // left to the database
		Name   string  `fake:"person.fullName"`
		Email  string  `fake:"-"` // set below, unique
		Age    int     `fake:"number.int:min=18,max=80"`
		City   string  `fake:"location.city"`
		Orders []Order `fake:"fill" fakesize:"1,3"`
	}

	f := faker.New(7)
	f.RefDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) // dates relative to a fixed day

	var users []User
	if err := f.FillSlice(&users, 2); err != nil {
		panic(err)
	}
	for i := range users {
		users[i].Email = f.Unique().Email()
	}
	for _, u := range users {
		fmt.Printf("%s <%s>, %d, %s\n", u.Name, u.Email, u.Age, u.City)
		for _, o := range u.Orders {
			fmt.Printf("  %.8s %-7s %7.2f %s\n", o.ID, o.Status, o.Total, o.Placed.Format("2006-01-02"))
		}
	}
	// Output:
	// Janae Wolff <Rachael_Rempel76@hotmail.com>, 49, West Penelopebury
	//   4e37e09f shipped  209.49 2025-09-28
	// Lyda Johns <Kim.Weissnat@hotmail.com>, 23, Wilkinsonchester
	//   493ffd7d new      240.55 2025-02-23
}
