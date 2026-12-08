package model

import (
	"html/template"
	"uuid"
)

type Card struct {
	ID      uuid.UUID
	Name    string
	Cost    int
	Type    string
	Rarity  string
	Effects []string
}

type DeckPage struct {
	Title        string
	Cards        *[]Card
	Template     *template.Template
	ActivePage   string
	ActiveFilter string
}

type UserPage struct {
	Nickname   string
	Template   *template.Template
	ActivePage string
}

func NewSampleCards() []Card {
	return []Card{
		{
			ID:      uuid.New(),
			Name:    "Relâmpago",
			Cost:    2,
			Type:    "Feitiço",
			Rarity:  "Comum",
			Effects: []string{"Dano rápido", "Atordoa"},
		},
		{
			ID:      uuid.New(),
			Name:    "Guardião de Bronze",
			Cost:    4,
			Type:    "Criatura",
			Rarity:  "Rara",
			Effects: []string{"Bloqueia 2", "Imune a fogo"},
		},
		{
			ID:      uuid.New(),
			Name:    "Ampulheta do Tempo",
			Cost:    3,
			Type:    "Artefato",
			Rarity:  "Épica",
			Effects: []string{"Compra 1 carta", "Reduz custo em 1"},
		},
		{
			ID:      uuid.New(),
			Name:    "Escudo de Égide",
			Cost:    1,
			Type:    "Encantamento",
			Rarity:  "Incomum",
			Effects: []string{"Absorve 3 de dano"},
		},
		{
			ID:      uuid.New(),
			Name:    "Dragão de Obsidiana",
			Cost:    7,
			Type:    "Criatura",
			Rarity:  "Lendária",
			Effects: []string{"Voo", "Sopro ígneo", "Intocável ao entrar"},
		},
		{
			ID:      uuid.New(),
			Name:    "Névoa Arcana",
			Cost:    2,
			Type:    "Feitiço",
			Rarity:  "Incomum",
			Effects: []string{},
		},
		{
			ID:      uuid.New(),
			Name:    "Lâmina Sussurrante",
			Cost:    3,
			Type:    "Artefato",
			Rarity:  "Rara",
			Effects: []string{"Golpe duplo", "Drena 1 de vida"},
		},
		// --- Novas cartas ---
		{
			ID:      uuid.New(),
			Name:    "Lobo das Sombras",
			Cost:    2,
			Type:    "Criatura",
			Rarity:  "Comum",
			Effects: []string{"Furtividade", "Ataque rápido"},
		},
		{
			ID:      uuid.New(),
			Name:    "Chuva de Meteoros",
			Cost:    6,
			Type:    "Feitiço",
			Rarity:  "Épica",
			Effects: []string{"Dano em área", "Queima por 2 turnos"},
		},
		{
			ID:      uuid.New(),
			Name:    "Benção da Floresta",
			Cost:    2,
			Type:    "Encantamento",
			Rarity:  "Comum",
			Effects: []string{"Cura 2 de vida por turno"},
		},
		{
			ID:      uuid.New(),
			Name:    "Cálice de Sangue",
			Cost:    4,
			Type:    "Artefato",
			Rarity:  "Rara",
			Effects: []string{"Sacrifica 1 de vida", "Compra 2 cartas"},
		},
		{
			ID:      uuid.New(),
			Name:    "Santuário Esquecido",
			Cost:    0,
			Type:    "Terreno",
			Rarity:  "Incomum",
			Effects: []string{"Gera 1 de mana extra"},
		},
		{
			ID:      uuid.New(),
			Name:    "Golem de Cristal",
			Cost:    5,
			Type:    "Criatura",
			Rarity:  "Incomum",
			Effects: []string{"Reflete 1 de dano mágico"},
		},
		{
			ID:      uuid.New(),
			Name:    "Pacto Sombrio",
			Cost:    4,
			Type:    "Encantamento",
			Rarity:  "Lendária",
			Effects: []string{"Dobra o ataque das criaturas", "Perde 2 de vida ao final do turno"},
		},
		{
			ID:      uuid.New(),
			Name:    "Vulcão Adormecido",
			Cost:    0,
			Type:    "Terreno",
			Rarity:  "Rara",
			Effects: []string{"Causa 1 de dano a todos ao ser ativado"},
		},
	}
}

func NewUser() *UserPage {
	return &UserPage{
		Nickname: "Dante-vida-Loka",
	}
}
