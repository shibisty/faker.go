package faker

// Modules whose methods pick from a locale list, ported from faker.js.

// AnimalModule is faker.animal: animal names by kind.
type AnimalModule struct{ f *Faker }

// Bear returns a bear species.
func (m *AnimalModule) Bear() string { return m.f.pickDef("animal", "bear") }

// Bird returns a bird species.
func (m *AnimalModule) Bird() string { return m.f.pickDef("animal", "bird") }

// Cat returns a cat breed.
func (m *AnimalModule) Cat() string { return m.f.pickDef("animal", "cat") }

// Cetacean returns a whale or dolphin species.
func (m *AnimalModule) Cetacean() string { return m.f.pickDef("animal", "cetacean") }

// Cow returns a cattle breed.
func (m *AnimalModule) Cow() string { return m.f.pickDef("animal", "cow") }

// Crocodilia returns a crocodilian species.
func (m *AnimalModule) Crocodilia() string { return m.f.pickDef("animal", "crocodilia") }

// Dog returns a dog breed.
func (m *AnimalModule) Dog() string { return m.f.pickDef("animal", "dog") }

// Fish returns a fish species.
func (m *AnimalModule) Fish() string { return m.f.pickDef("animal", "fish") }

// Horse returns a horse breed.
func (m *AnimalModule) Horse() string { return m.f.pickDef("animal", "horse") }

// Insect returns an insect species.
func (m *AnimalModule) Insect() string { return m.f.pickDef("animal", "insect") }

// Lion returns a lion subspecies.
func (m *AnimalModule) Lion() string { return m.f.pickDef("animal", "lion") }

// PetName returns a pet name.
func (m *AnimalModule) PetName() string { return m.f.pickDef("animal", "pet_name") }

// Rabbit returns a rabbit breed.
func (m *AnimalModule) Rabbit() string { return m.f.pickDef("animal", "rabbit") }

// Rodent returns a rodent species.
func (m *AnimalModule) Rodent() string { return m.f.pickDef("animal", "rodent") }

// Snake returns a snake species.
func (m *AnimalModule) Snake() string { return m.f.pickDef("animal", "snake") }

// Type returns an animal type such as "lion".
func (m *AnimalModule) Type() string { return m.f.pickDef("animal", "type") }

// BookModule is faker.book: book data.
type BookModule struct{ f *Faker }

// Author returns a book author.
func (m *BookModule) Author() string { return m.f.pickDef("book", "author") }

// Format returns a book format such as "Hardcover".
func (m *BookModule) Format() string { return m.f.pickDef("book", "format") }

// Genre returns a book genre.
func (m *BookModule) Genre() string { return m.f.pickDef("book", "genre") }

// Publisher returns a publisher.
func (m *BookModule) Publisher() string { return m.f.pickDef("book", "publisher") }

// Series returns a book series.
func (m *BookModule) Series() string { return m.f.pickDef("book", "series") }

// Title returns a book title.
func (m *BookModule) Title() string { return m.f.pickDef("book", "title") }

// DatabaseModule is faker.database: database columns, types, engines and ids.
type DatabaseModule struct{ f *Faker }

// Collation returns a collation such as "utf8_unicode_ci".
func (m *DatabaseModule) Collation() string { return m.f.pickDef("database", "collation") }

// Column returns a column name such as "createdAt".
func (m *DatabaseModule) Column() string { return m.f.pickDef("database", "column") }

// Engine returns a storage engine such as "InnoDB".
func (m *DatabaseModule) Engine() string { return m.f.pickDef("database", "engine") }

// Type returns a column type such as "varchar".
func (m *DatabaseModule) Type() string { return m.f.pickDef("database", "type") }

// FoodModule is faker.food: dishes and ingredients.
type FoodModule struct{ f *Faker }

// Adjective returns a food adjective such as "crispy".
func (m *FoodModule) Adjective() string { return m.f.pickDef("food", "adjective") }

// EthnicCategory returns a cuisine such as "Italian".
func (m *FoodModule) EthnicCategory() string { return m.f.pickDef("food", "ethnic_category") }

// Fruit returns a fruit.
func (m *FoodModule) Fruit() string { return m.f.pickDef("food", "fruit") }

// Ingredient returns an ingredient.
func (m *FoodModule) Ingredient() string { return m.f.pickDef("food", "ingredient") }

// Meat returns a meat.
func (m *FoodModule) Meat() string { return m.f.pickDef("food", "meat") }

// Spice returns a spice.
func (m *FoodModule) Spice() string { return m.f.pickDef("food", "spice") }

// Vegetable returns a vegetable.
func (m *FoodModule) Vegetable() string { return m.f.pickDef("food", "vegetable") }

// HackerModule is faker.hacker: IT jargon.
type HackerModule struct{ f *Faker }

// Abbreviation returns an abbreviation such as "TCP".
func (m *HackerModule) Abbreviation() string { return m.f.pickDef("hacker", "abbreviation") }

// Adjective returns an adjective such as "wireless".
func (m *HackerModule) Adjective() string { return m.f.pickDef("hacker", "adjective") }

// Ingverb returns an -ing verb such as "bypassing".
func (m *HackerModule) Ingverb() string { return m.f.pickDef("hacker", "ingverb") }

// Noun returns a noun such as "driver".
func (m *HackerModule) Noun() string { return m.f.pickDef("hacker", "noun") }

// Verb returns a verb such as "parse".
func (m *HackerModule) Verb() string { return m.f.pickDef("hacker", "verb") }

// MedicalModule is faker.medical: medical data.
type MedicalModule struct{ f *Faker }

// Allergen returns an allergen.
func (m *MedicalModule) Allergen() string { return m.f.pickDef("medical", "allergen") }

// BloodType returns a blood type such as "A+".
func (m *MedicalModule) BloodType() string { return m.f.pickDef("medical", "blood_type") }

// Condition returns a medical condition.
func (m *MedicalModule) Condition() string { return m.f.pickDef("medical", "condition") }

// Department returns a hospital department.
func (m *MedicalModule) Department() string { return m.f.pickDef("medical", "department") }

// DrugName returns a drug name.
func (m *MedicalModule) DrugName() string { return m.f.pickDef("medical", "drug_name") }

// Procedure returns a medical procedure.
func (m *MedicalModule) Procedure() string { return m.f.pickDef("medical", "procedure") }

// Specialty returns a medical specialty.
func (m *MedicalModule) Specialty() string { return m.f.pickDef("medical", "specialty") }

// Symptom returns a symptom.
func (m *MedicalModule) Symptom() string { return m.f.pickDef("medical", "symptom") }

// MusicModule is faker.music: music data.
type MusicModule struct{ f *Faker }

// Album returns an album name.
func (m *MusicModule) Album() string { return m.f.pickDef("music", "album") }

// Artist returns an artist.
func (m *MusicModule) Artist() string { return m.f.pickDef("music", "artist") }

// Genre returns a music genre.
func (m *MusicModule) Genre() string { return m.f.pickDef("music", "genre") }

// SongName returns a song name.
func (m *MusicModule) SongName() string { return m.f.pickDef("music", "song_name") }

// VehicleModule is faker.vehicle: vehicles.
type VehicleModule struct{ f *Faker }

// Bicycle returns a bicycle type.
func (m *VehicleModule) Bicycle() string { return m.f.pickDef("vehicle", "bicycle_type") }

// Fuel returns a fuel type.
func (m *VehicleModule) Fuel() string { return m.f.pickDef("vehicle", "fuel") }

// Manufacturer returns a manufacturer such as "Tesla".
func (m *VehicleModule) Manufacturer() string { return m.f.pickDef("vehicle", "manufacturer") }

// Model returns a model such as "Model S".
func (m *VehicleModule) Model() string { return m.f.pickDef("vehicle", "model") }

// Type returns a vehicle type such as "Sedan".
func (m *VehicleModule) Type() string { return m.f.pickDef("vehicle", "type") }

// AirlineModule is faker.airline: airlines, airports, flights and seats.
type AirlineModule struct{ f *Faker }

// ScienceModule is faker.science: chemical elements and units.
type ScienceModule struct{ f *Faker }

func init() {
	registerMethod("animal.bear", func(f *Faker, p []any) any { return f.Animal.Bear() })
	registerMethod("animal.bird", func(f *Faker, p []any) any { return f.Animal.Bird() })
	registerMethod("animal.cat", func(f *Faker, p []any) any { return f.Animal.Cat() })
	registerMethod("animal.cetacean", func(f *Faker, p []any) any { return f.Animal.Cetacean() })
	registerMethod("animal.cow", func(f *Faker, p []any) any { return f.Animal.Cow() })
	registerMethod("animal.crocodilia", func(f *Faker, p []any) any { return f.Animal.Crocodilia() })
	registerMethod("animal.dog", func(f *Faker, p []any) any { return f.Animal.Dog() })
	registerMethod("animal.fish", func(f *Faker, p []any) any { return f.Animal.Fish() })
	registerMethod("animal.horse", func(f *Faker, p []any) any { return f.Animal.Horse() })
	registerMethod("animal.insect", func(f *Faker, p []any) any { return f.Animal.Insect() })
	registerMethod("animal.lion", func(f *Faker, p []any) any { return f.Animal.Lion() })
	registerMethod("animal.petName", func(f *Faker, p []any) any { return f.Animal.PetName() })
	registerMethod("animal.rabbit", func(f *Faker, p []any) any { return f.Animal.Rabbit() })
	registerMethod("animal.rodent", func(f *Faker, p []any) any { return f.Animal.Rodent() })
	registerMethod("animal.snake", func(f *Faker, p []any) any { return f.Animal.Snake() })
	registerMethod("animal.type", func(f *Faker, p []any) any { return f.Animal.Type() })
	registerMethod("book.author", func(f *Faker, p []any) any { return f.Book.Author() })
	registerMethod("book.format", func(f *Faker, p []any) any { return f.Book.Format() })
	registerMethod("book.genre", func(f *Faker, p []any) any { return f.Book.Genre() })
	registerMethod("book.publisher", func(f *Faker, p []any) any { return f.Book.Publisher() })
	registerMethod("book.series", func(f *Faker, p []any) any { return f.Book.Series() })
	registerMethod("book.title", func(f *Faker, p []any) any { return f.Book.Title() })
	registerMethod("database.collation", func(f *Faker, p []any) any { return f.Database.Collation() })
	registerMethod("database.column", func(f *Faker, p []any) any { return f.Database.Column() })
	registerMethod("database.engine", func(f *Faker, p []any) any { return f.Database.Engine() })
	registerMethod("database.type", func(f *Faker, p []any) any { return f.Database.Type() })
	registerMethod("food.adjective", func(f *Faker, p []any) any { return f.Food.Adjective() })
	registerMethod("food.ethnicCategory", func(f *Faker, p []any) any { return f.Food.EthnicCategory() })
	registerMethod("food.fruit", func(f *Faker, p []any) any { return f.Food.Fruit() })
	registerMethod("food.ingredient", func(f *Faker, p []any) any { return f.Food.Ingredient() })
	registerMethod("food.meat", func(f *Faker, p []any) any { return f.Food.Meat() })
	registerMethod("food.spice", func(f *Faker, p []any) any { return f.Food.Spice() })
	registerMethod("food.vegetable", func(f *Faker, p []any) any { return f.Food.Vegetable() })
	registerMethod("hacker.abbreviation", func(f *Faker, p []any) any { return f.Hacker.Abbreviation() })
	registerMethod("hacker.adjective", func(f *Faker, p []any) any { return f.Hacker.Adjective() })
	registerMethod("hacker.ingverb", func(f *Faker, p []any) any { return f.Hacker.Ingverb() })
	registerMethod("hacker.noun", func(f *Faker, p []any) any { return f.Hacker.Noun() })
	registerMethod("hacker.verb", func(f *Faker, p []any) any { return f.Hacker.Verb() })
	registerMethod("medical.allergen", func(f *Faker, p []any) any { return f.Medical.Allergen() })
	registerMethod("medical.bloodType", func(f *Faker, p []any) any { return f.Medical.BloodType() })
	registerMethod("medical.condition", func(f *Faker, p []any) any { return f.Medical.Condition() })
	registerMethod("medical.department", func(f *Faker, p []any) any { return f.Medical.Department() })
	registerMethod("medical.drugName", func(f *Faker, p []any) any { return f.Medical.DrugName() })
	registerMethod("medical.procedure", func(f *Faker, p []any) any { return f.Medical.Procedure() })
	registerMethod("medical.specialty", func(f *Faker, p []any) any { return f.Medical.Specialty() })
	registerMethod("medical.symptom", func(f *Faker, p []any) any { return f.Medical.Symptom() })
	registerMethod("music.album", func(f *Faker, p []any) any { return f.Music.Album() })
	registerMethod("music.artist", func(f *Faker, p []any) any { return f.Music.Artist() })
	registerMethod("music.genre", func(f *Faker, p []any) any { return f.Music.Genre() })
	registerMethod("music.songName", func(f *Faker, p []any) any { return f.Music.SongName() })
	registerMethod("vehicle.bicycle", func(f *Faker, p []any) any { return f.Vehicle.Bicycle() })
	registerMethod("vehicle.fuel", func(f *Faker, p []any) any { return f.Vehicle.Fuel() })
	registerMethod("vehicle.manufacturer", func(f *Faker, p []any) any { return f.Vehicle.Manufacturer() })
	registerMethod("vehicle.model", func(f *Faker, p []any) any { return f.Vehicle.Model() })
	registerMethod("vehicle.type", func(f *Faker, p []any) any { return f.Vehicle.Type() })
}
