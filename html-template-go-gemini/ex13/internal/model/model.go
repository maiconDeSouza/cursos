package model

import (
	"html/template"
	"uuid"
)

type Room struct {
	ID       uuid.UUID
	Name     string
	Capacity int
	Booked   bool
	BookedBy string
}

func NewRoom() *[]Room {
	InitialRooms := &[]Room{
		// --- SMALL (0 a 8) ---
		{
			ID:       uuid.New(),
			Name:     "Cabine Focus 01",
			Capacity: 1,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Cabine Duo 02",
			Capacity: 2,
			Booked:   true,
			BookedBy: "Lucas Ferreira",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Aquário",
			Capacity: 4,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Ideação",
			Capacity: 6,
			Booked:   true,
			BookedBy: "Camila Rocha",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala de Reunião Alpha",
			Capacity: 8,
			Booked:   true,
			BookedBy: "Mariana Silva",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala de Reunião Beta",
			Capacity: 8,
			Booked:   false,
			BookedBy: "",
		},

		// --- MEDIUM (9 a 15) ---
		{
			ID:       uuid.New(),
			Name:     "Sala Sprint A",
			Capacity: 9,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Design Thinking",
			Capacity: 10,
			Booked:   true,
			BookedBy: "Squad UX/UI",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Criativa",
			Capacity: 12,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Diretoria Norte",
			Capacity: 12,
			Booked:   true,
			BookedBy: "Carlos Eduardo",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Planejamento",
			Capacity: 14,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Conselho",
			Capacity: 15,
			Booked:   true,
			BookedBy: "Diretoria Executiva",
		},

		// --- LARGE (16+) ---
		{
			ID:       uuid.New(),
			Name:     "Sala Treinamento 01",
			Capacity: 16,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Sala Workshop Sul",
			Capacity: 20,
			Booked:   true,
			BookedBy: "RH & Cultura",
		},
		{
			ID:       uuid.New(),
			Name:     "Auditório Secundário",
			Capacity: 25,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Auditório Principal",
			Capacity: 30,
			Booked:   true,
			BookedBy: "Equipe de Produto",
		},
		{
			ID:       uuid.New(),
			Name:     "Espaço Town Hall",
			Capacity: 50,
			Booked:   false,
			BookedBy: "",
		},
		{
			ID:       uuid.New(),
			Name:     "Anfiteatro Eventos",
			Capacity: 80,
			Booked:   true,
			BookedBy: "Comitê de Tecnologia",
		},
	}

	return InitialRooms
}

type Pages struct {
	Rooms    *[]Room
	Template *template.Template
	Title    string
}

type PagesDetails struct {
	Room     *Room
	Template *template.Template
	Title    string
}
