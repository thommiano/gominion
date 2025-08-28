package models

import (
	"fmt"
	"math/rand/v2"
)

type Player struct {
	PlayerName string
	Discard    []GameObject
	Deck       []GameObject
	Hand       []GameObject
	Played     []GameObject
	Draws      int
	Actions    int
	Buys       int
	Money      int
}

func (p *Player) GetCompleteDeck() []GameObject {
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
	p.Discard = []GameObject{}           // empty discard
	p.Deck = append(p.Deck, transfer...) // append randomized slize to deck
}

func (p *Player) InitializeDeck() {
	// TODO: Make this configurable
	p.Discard = append(p.Discard, GiveXInstances(3, Estate)...)
	p.Discard = append(p.Discard, GiveXInstances(7, Copper)...)
	p.ShuffleDiscardToDeck()
}

func (p *Player) ReplenishPlayerState() {
	p.Actions += 1
	p.Buys += 1
}

func (p *Player) DrawCardFromDeck() GameObject {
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

func (p *Player) PlayCard(card Card) {
	// Play a card from the hand
	// TODO: Implement interface for keyboard input
}

func (s *Supply) GetCardInstanceFromName(cardName string) Card {
	for _, card := range s.SupplyCards {
		if card.Name == cardName {
			return card
		}
	}
	// TODO fix this, not how we wan tto do this
	return Curse
}

// The point of using card instead of cardName was to be able to append
// the card itself here. Otherwise it seems like you'd need to pass
// through a map
func (p *Player) TakeCardFromSupply(cardName string, supply *Supply) bool {
	if supply.SubtractCard(cardName) {
		p.Discard = append(p.Discard, cardName)
		return true
	} else {
		fmt.Printf("Failed to take card %s from supply.\n", cardName)
		return false
	}

}

func (p *Player) MoveHandToDiscard() {
	if len(p.Hand) > 0 {
		transfer := p.Hand
		p.Hand = []GameObject{}                    // empty hand
		p.Discard = append(p.Discard, transfer...) // append previous hand to discard
	}
}

func (p *Player) MovePlayedToDiscard() {
	if len(p.Played) > 0 {
		transfer := p.Played
		p.Played = []GameObject{}                  // empty played
		p.Discard = append(p.Discard, transfer...) // append previous hand to discard
	}
}

func (p *Player) ActionPhase() {
	// Give the player a chance to play action cards
}

func (p *Player) BuyPhase(supply *Supply) {
	// Give the player a chance to buy cards
	// TODO figure out how to handle keyboard input for buying cards
	// and how to handle logic for if user attempts to take a card
	for {
		fmt.Println("Player has", p.Buys, "buys left.")
		if p.Buys > 0 {
			playerEndsPhase := false // TODO: replace with input
			if !playerEndsPhase {
				playerSelectedCard := Copper.Card // TODO: replace with input
				if p.TakeCardFromSupply(playerSelectedCard.Name, supply) {
					p.Buys-- // Decrement buys after a successful purchase
				} else {
					fmt.Println("Failed to buy card.")
				}
			} else {
				fmt.Println("Player ends buy phase.")
				break // Exit the buy phase if player chooses to end it
			}
		} else {
			fmt.Println("No buys left for this turn.")
			break // Exit the buy phase if no buys left
		}
	}
}

func (p *Player) DrawXCardsFromDeck(x int) {
	for i := 0; i < x; i++ {
		p.DrawCardFromDeck()
	}
}

func (p *Player) CleanupPhase() {
	p.MoveHandToDiscard()
	p.MovePlayedToDiscard()
	// TODO: Make range configurable
	p.DrawXCardsFromDeck(5)
	p.ReplenishPlayerState()
}

// func (p *Player) DrawCardFromDeck(number_of_cards int) Card {
// 	return nil
// }

func (p *Player) TallyScore() int {
	deck := p.GetCompleteDeck()
	total := 0
	for _, card := range deck {
		switch c := card.(type) {
		case VictoryCard:
			total += c.VictoryPointFunc(len(deck))
		}
	}
	return total
}
