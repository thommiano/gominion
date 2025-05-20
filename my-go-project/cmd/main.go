package main

import (
	"fmt"
	"math/rand"
	"my-go-project/pkg/utils"
)

func GiveXInstances(x int, g utils.GameObject) []utils.GameObject {
	// Create a slice of GameObject with x instances of the given card
	objects := make([]utils.GameObject, x)
	for i := 0; i < x; i++ {
		objects[i] = g
	}
	return objects
}

type Player struct {
	Discard []utils.GameObject
	Deck    []utils.GameObject
	Hand    []utils.GameObject
	Played  []utils.GameObject
	Draws   int
	Actions int
	Buys    int
	Money   int
}

func (p *Player) GetCompleteDeck() []utils.GameObject {
	// Return the complete deck, including discard and hand
	completeDeck := append(p.Deck, p.Discard...)
	completeDeck = append(completeDeck, p.Hand...)
	completeDeck = append(completeDeck, p.Played...)
	return completeDeck
}

func (p *Player) GetDeckSize() int {
	return len(p.Deck)
}
func (p *Player) GetHandSize() int {
	return len(p.Hand)
}
func (p *Player) GetDiscardSize() int {
	return len(p.Discard)
}
func (p *Player) GetPlayedSize() int {
	return len(p.Played)
}

func (p *Player) ShuffleDiscardToDeck() {
	// randomize discard slice
	rand.Shuffle(len(p.Discard), func(i, j int) {
		p.Discard[i], p.Discard[j] = p.Discard[j], p.Discard[i]
	})
	transfer := p.Discard                // stage cards so that Discard is empty when cards appened to deck
	p.Discard = []utils.GameObject{}     // empty discard
	p.Deck = append(p.Deck, transfer...) // append randomized slize to deck
}

func (p *Player) InitializeDeck() {
	// TODO: Make this configurable
	p.Discard = append(p.Discard, GiveXInstances(3, utils.Estate)...)
	p.Discard = append(p.Discard, GiveXInstances(7, utils.Copper)...)
	p.ShuffleDiscardToDeck()
}

func (p *Player) ReplenishPlayerState() {
	p.Actions += 1
	p.Buys += 1
}

func (p *Player) DrawCardFromDeck() utils.GameObject {
	// Draw a card from the deck and add it to the hand
	if len(p.Deck) == 0 {
		p.ShuffleDiscardToDeck()
	}
	if len(p.Deck) > 0 {
		card := p.Deck[0]             // Get the top card from the deck
		p.Deck = p.Deck[1:]           // Remove the top card from the deck
		p.Hand = append(p.Hand, card) // Add the card to the hand
		return card
	}
	return nil // Return nil if the deck is empty
}

func (p *Player) PlayCard(card utils.GameObject) {
	// Play a card from the hand
	// TODO: Implement interface for keyboard input
}

func (p *Player) MoveHandToDiscard() {
	if len(p.Hand) > 0 {
		transfer := p.Hand
		p.Hand = []utils.GameObject{}              // empty hand
		p.Discard = append(p.Discard, transfer...) // append previous hand to discard
	}
}

func (p *Player) MovePlayedToDiscard() {
	if len(p.Played) > 0 {
		transfer := p.Played
		p.Played = []utils.GameObject{}            // empty played
		p.Discard = append(p.Discard, transfer...) // append previous hand to discard
	}
}

func (p *Player) CleanupPhase() {
	p.MoveHandToDiscard()
	p.MovePlayedToDiscard()
	// TODO: Make range configurable
	for i := 0; i < 5; i++ {
		p.DrawCardFromDeck()
	}
	p.ReplenishPlayerState()
}

// func (p *Player) DrawCardFromDeck(number_of_cards int) utils.Card {
// 	return nil
// }

func (p *Player) TallyScore() int {
	deck := p.GetCompleteDeck()
	total := 0
	for _, card := range deck {
		switch c := card.(type) {
		case utils.VictoryCard:
			total += c.VictoryFunction(len(deck))
		}
	}
	return total
}

// Victory cards can have a score function associated with them
// Estates function could be to add 1 point (not a static value)
// Gardens function is to sum deck size and divide by 10
func TallyCopperCards(treasureCards []utils.TreasureCard) int {
	total := 0
	for _, card := range treasureCards {
		if card.Name == "Copper" {
			total += card.TreasureAmount
		}
	}
	return total
}

func main() {

	player1 := Player{}

	player1.InitializeDeck()
	fmt.Println("Player 1 Starting Deck:", player1.Deck)

	player1.CleanupPhase()
	fmt.Println("Player 1 Hand:", player1.Hand)
	fmt.Println("Player 1 Discard:", player1.Discard)
	fmt.Println("Player 1 Played:", player1.Played)
	fmt.Println("Player 1 Deck after beginning turn:", player1.Deck)

	gameScore := player1.TallyScore()
	fmt.Println("Game Score:", gameScore)
}
