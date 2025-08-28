package models

import "fmt"

type CardInterface interface {
	// GetCardFromSupply()
}

type Card struct {
	// CardType string // "Victory", "Treasure", "Action", "ActionAttack", "ActionReaction", "ActionDuration"
	Name string
	Cost int
	// VictoryPointFunc func(int) int
}

// func(c *Card) GetCardFromSource(s *Supply)

// var Curse = Card{
// 	CardType: "CurseCard",
// 	Name:     "Curse",
// 	Cost:     0,
// 	// VictoryPointFunc: func(_ int) int {
// 	// 	return -1
// 	// },
// }

func (c Card) PrintName() {
	fmt.Println("Card Name:", c.Name)
}

type CurseCard struct {
	Card
	VictoryPointFunc func(int) int
}

var Curse = CurseCard{
	Card: Card{
		Name: "Curse",
		Cost: 0,
	},
	VictoryPointFunc: func(_ int) int {
		return -1
	},
}

type VictoryCard struct {
	Card
	VictoryPointFunc func(int) int
	// DerivedPoints int
	// Think through how to calculate derived points
	// at the end of the game.
	// Gardens: 1 point for every 10 cards in your deck
}

// func (v VictoryCard) GetVictoryPoints(x int) int {
// 	return v.VictoryPointFunc(x)
// }

var Estate = VictoryCard{
	Card: Card{
		Name: "Estate",
		Cost: 2,
	},
	VictoryPointFunc: func(_ int) int {
		return 1
	},
}

var Duchy = VictoryCard{
	Card: Card{
		Name: "Duchy",
		Cost: 5,
	},
	VictoryPointFunc: func(_ int) int {
		return 3
	},
}

var Province = VictoryCard{
	Card: Card{
		Name: "Province",
		Cost: 8,
	},
	VictoryPointFunc: func(_ int) int {
		return 6
	},
}

var Gardens = VictoryCard{
	Card: Card{
		Name: "Gardens",
		Cost: 4,
	},
	VictoryPointFunc: func(deckSize int) int {
		return deckSize / 10
	},
}

// // The Curse card is a special type of Victory card that has negative victory points.
// type CurseCard struct {
// 	Card
// 	CursePoints int
// }

type TreasureCard struct {
	Card
	TreasureAmount int
}

var Copper = TreasureCard{
	Card: Card{
		Name: "Copper",
		Cost: 0,
	},
	TreasureAmount: 1,
}

var Silver = TreasureCard{
	Card: Card{
		Name: "Silver",
		Cost: 3,
	},
	TreasureAmount: 2,
}

var Gold = TreasureCard{
	Card: Card{
		Name: "Gold",
		Cost: 6,
	},
	TreasureAmount: 3,
}

type ActionCard struct {
	Card
	Actions int
	// Buys          int
	// Money         int
	// VictoryPoints int
	CardDraw int
	// CardGain      int
	// CardTrash     int
	// CardDiscard   int
}

var Village = ActionCard{
	Card: Card{
		Name: "Village",
		Cost: 3,
	},
	Actions:  2,
	CardDraw: 1,
}

// type AttackCard struct {
//     ActionCard
//     AttackEffect string
// }

// type ReactionCard struct {
//     ActionCard
//     ReactionEffect string
// }

// type DurationCard struct {
//     ActionCard
//     DurationEffect string
// }
