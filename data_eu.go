package faker

// German (de)
var (
	deFirstNamesMale = []string{
		"Lukas", "Leon", "Finn", "Jonas", "Paul", "Elias", "Felix", "Maximilian",
		"Noah", "Ben", "Luis", "Henry", "Emil", "Theo", "Anton", "Jakob", "Moritz",
		"Tim", "Julian", "Niklas", "Florian", "Tobias", "Stefan", "Michael", "Thomas",
	}
	deFirstNamesFemale = []string{
		"Emma", "Mia", "Hannah", "Sofia", "Emilia", "Lina", "Lea", "Marie", "Anna",
		"Lena", "Clara", "Ella", "Laura", "Johanna", "Charlotte", "Paula", "Greta",
		"Katharina", "Sarah", "Julia", "Sabine", "Petra", "Monika", "Ursula", "Jana",
	}
	deLastNames = []string{
		"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker",
		"Schulz", "Hoffmann", "Schäfer", "Koch", "Bauer", "Richter", "Klein", "Wolf",
		"Schröder", "Neumann", "Schwarz", "Zimmermann", "Braun", "Krüger", "Hofmann", "Hartmann",
	}
	deCities = []string{
		"Berlin", "Hamburg", "München", "Köln", "Frankfurt am Main", "Stuttgart",
		"Düsseldorf", "Leipzig", "Dortmund", "Essen", "Bremen", "Dresden", "Hannover",
		"Nürnberg", "Duisburg", "Bochum", "Bonn", "Münster", "Karlsruhe", "Mannheim",
	}
	deStreets = []string{
		"Hauptstraße", "Schulstraße", "Gartenstraße", "Bahnhofstraße", "Dorfstraße",
		"Bergstraße", "Lindenstraße", "Kirchstraße", "Waldstraße", "Ringstraße",
		"Goethestraße", "Schillerstraße", "Am Markt", "Rosenweg", "Birkenweg",
	}
)

// French (fr)
var (
	frFirstNamesMale = []string{
		"Gabriel", "Léo", "Raphaël", "Louis", "Lucas", "Jules", "Hugo", "Arthur",
		"Adam", "Nathan", "Paul", "Tom", "Théo", "Noah", "Maël", "Sacha", "Victor",
		"Antoine", "Julien", "Nicolas", "Pierre", "Thomas", "Mathieu", "François", "Olivier",
	}
	frFirstNamesFemale = []string{
		"Jade", "Louise", "Emma", "Alice", "Ambre", "Lina", "Rose", "Chloé", "Léa",
		"Anna", "Mila", "Julia", "Inès", "Manon", "Camille", "Juliette", "Zoé",
		"Sarah", "Lucie", "Marie", "Claire", "Sophie", "Nathalie", "Isabelle", "Élodie",
	}
	frLastNames = []string{
		"Martin", "Bernard", "Thomas", "Petit", "Robert", "Richard", "Durand", "Dubois",
		"Moreau", "Laurent", "Simon", "Michel", "Lefèvre", "Leroy", "Roux", "David",
		"Bertrand", "Morel", "Fournier", "Girard", "Bonnet", "Dupont", "Lambert", "Fontaine",
	}
	frCities = []string{
		"Paris", "Marseille", "Lyon", "Toulouse", "Nice", "Nantes", "Montpellier",
		"Strasbourg", "Bordeaux", "Lille", "Rennes", "Reims", "Toulon", "Grenoble",
		"Dijon", "Angers", "Nîmes", "Le Havre", "Brest", "Limoges",
	}
	frStreets = []string{
		"rue de la Paix", "rue Victor Hugo", "avenue Jean Jaurès", "rue Pasteur",
		"boulevard Voltaire", "rue de la République", "place de la Mairie", "rue du Moulin",
		"rue des Écoles", "avenue de la Gare", "rue Nationale", "chemin des Vignes",
	}
)

// Spanish (es)
var (
	esFirstNamesMale = []string{
		"Hugo", "Martín", "Lucas", "Mateo", "Leo", "Daniel", "Alejandro", "Pablo",
		"Manuel", "Álvaro", "Adrián", "David", "Mario", "Diego", "Javier", "Marcos",
		"Carlos", "José", "Antonio", "Francisco", "Juan", "Miguel", "Sergio", "Jorge", "Iván",
	}
	esFirstNamesFemale = []string{
		"Lucía", "Sofía", "Martina", "María", "Julia", "Paula", "Valeria", "Emma",
		"Daniela", "Carla", "Alba", "Noa", "Alma", "Sara", "Carmen", "Elena", "Laura",
		"Ana", "Isabel", "Marta", "Cristina", "Raquel", "Pilar", "Rosa", "Beatriz",
	}
	esLastNames = []string{
		"García", "Rodríguez", "González", "Fernández", "López", "Martínez", "Sánchez",
		"Pérez", "Gómez", "Martín", "Jiménez", "Ruiz", "Hernández", "Díaz", "Moreno",
		"Muñoz", "Álvarez", "Romero", "Alonso", "Gutiérrez", "Navarro", "Torres", "Domínguez",
	}
	esCities = []string{
		"Madrid", "Barcelona", "Valencia", "Sevilla", "Zaragoza", "Málaga", "Murcia",
		"Palma", "Las Palmas", "Bilbao", "Alicante", "Córdoba", "Valladolid", "Vigo",
		"Gijón", "Granada", "Vitoria", "A Coruña", "Elche", "Oviedo",
	}
	esStreets = []string{
		"Calle Mayor", "Calle Real", "Gran Vía", "Avenida de la Constitución",
		"Calle del Sol", "Plaza de España", "Calle de Alcalá", "Paseo del Prado",
		"Calle de la Iglesia", "Avenida Andalucía", "Calle Nueva", "Calle San José",
	}
)

// Polish (pl): last names change with gender (Kowalski/Kowalska).
var (
	plFirstNamesMale = []string{
		"Antoni", "Jan", "Jakub", "Aleksander", "Franciszek", "Szymon", "Filip",
		"Mikołaj", "Wojciech", "Kacper", "Adam", "Michał", "Marcel", "Stanisław",
		"Piotr", "Krzysztof", "Andrzej", "Tomasz", "Paweł", "Marcin", "Łukasz", "Grzegorz",
	}
	plFirstNamesFemale = []string{
		"Zofia", "Zuzanna", "Hanna", "Julia", "Laura", "Maja", "Oliwia", "Alicja",
		"Lena", "Pola", "Maria", "Anna", "Katarzyna", "Małgorzata", "Agnieszka",
		"Barbara", "Ewa", "Magdalena", "Joanna", "Aleksandra", "Monika", "Natalia",
	}
	plLastNamesMale = []string{
		"Nowak", "Kowalski", "Wiśniewski", "Wójcik", "Kowalczyk", "Kamiński", "Lewandowski",
		"Zieliński", "Szymański", "Woźniak", "Dąbrowski", "Kozłowski", "Jankowski", "Mazur",
		"Kwiatkowski", "Krawczyk", "Piotrowski", "Grabowski", "Nowakowski", "Pawłowski",
	}
	plLastNamesFemale = []string{
		"Nowak", "Kowalska", "Wiśniewska", "Wójcik", "Kowalczyk", "Kamińska", "Lewandowska",
		"Zielińska", "Szymańska", "Woźniak", "Dąbrowska", "Kozłowska", "Jankowska", "Mazur",
		"Kwiatkowska", "Krawczyk", "Piotrowska", "Grabowska", "Nowakowska", "Pawłowska",
	}
	plCities = []string{
		"Warszawa", "Kraków", "Wrocław", "Łódź", "Poznań", "Gdańsk", "Szczecin",
		"Bydgoszcz", "Lublin", "Białystok", "Katowice", "Gdynia", "Częstochowa",
		"Radom", "Rzeszów", "Toruń", "Kielce", "Olsztyn", "Opole", "Zielona Góra",
	}
	plStreets = []string{
		"ul. Główna", "ul. Polna", "ul. Leśna", "ul. Słoneczna", "ul. Krótka",
		"ul. Szkolna", "ul. Ogrodowa", "ul. Lipowa", "ul. Kościuszki", "ul. Mickiewicza",
		"ul. Długa", "ul. Kwiatowa", "al. Jana Pawła II", "ul. Piłsudskiego",
	}
)
