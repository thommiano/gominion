// List of cards:
// Victory Card
// Victory Points Value
// Cost
//

package utils

import "fmt"

var X = 1

type GameObject interface {
	// PrintName() string
	// GetVictoryPoints() int
}

type Card struct {
	Name string
	Cost int
}

func (c Card) PrintName() {
	fmt.Println("Card Name:", c.Name)
}

type VictoryCard struct {
	Card
	VictoryFunction func(int) int
	// DerivedPoints int
	// Think through how to calculate derived points
	// at the end of the game.
	// Gardens: 1 point for every 10 cards in your deck
}

// func (v VictoryCard) GetVictoryPoints(x int) int {
// 	return v.VictoryFunction(x)
// }

var Estate = VictoryCard{
	Card: Card{
		Name: "Estate",
		Cost: 2,
	},
	VictoryFunction: func(_ int) int {
		return 1
	},
}

var Gardens = VictoryCard{
	Card: Card{
		Name: "Gardens",
		Cost: 4,
	},
	VictoryFunction: func(deckSize int) int {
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

// type ActionCard struct {
// 	Card
// 	Actions       int
// 	Buys          int
// 	Money         int
// 	VictoryPoints int
// 	CardDraw      int
// 	CardGain      int
// 	CardTrash     int
// 	CardDiscard   int
// }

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
