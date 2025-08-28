package models

import (
	"encoding/json"
	"fmt"
)

type Game struct {
	Players          []Player
	Supply           Supply
	EndgameCondition func() bool
	IsEndgame        bool
	CurrentPlayerIdx int
	CurrentPlayer    Player
	CurrentPhase     *string
	CurrentTurn      int
}

func (g Game) InitializeGame() {
	g.Supply.InitializeSupply(len(g.Players))

	for i := 0; i < len(g.Players); i++ {
		g.Players[i].InitializeDeck()
		g.Players[i].DrawXCardsFromDeck(5)
		g.Players[i].Actions = 1
		g.Players[i].Buys = 1
	}

	g.CurrentPlayerIdx = 0
	g.CurrentPlayer = g.Players[g.CurrentPlayerIdx]
	g.CurrentPhase = nil
	g.CurrentTurn = 0

}

// func (s *Supply) IsMissing

func (g *Game) PlayerTurn(CurrentPhase string) {
	g.CurrentPhase = &CurrentPhase
	for {
		if g.CurrentPhase != nil {
			if *g.CurrentPhase == "action" {
				g.CurrentPlayer.ActionPhase()
				// Multiple ways we could go about this:(1) have ending action phase set current phase to "buy" or
				// (2) check if phase is still action here and if so and if out of actions set phase to "buy"
				if *g.CurrentPhase == "action" && g.CurrentPlayer.Actions == 0 {
					*g.CurrentPhase = "buy" // end action phase if no actions left
				}
			} else if *g.CurrentPhase == "buy" {
				g.CurrentPlayer.BuyPhase(&g.Supply)
				if *g.CurrentPhase == "buy" && g.CurrentPlayer.Buys == 0 {
					*g.CurrentPhase = "cleanup" // end buy phase if no buys left
				}
			} else if *g.CurrentPhase == "cleanup" {
				g.CurrentPlayer.CleanupPhase()
				if *g.CurrentPhase == "cleanup" {

					g.CurrentPhase = nil // reset phase

					if g.EndgameCondition() {
						g.IsEndgame = true // set endgame flag
					} else {
						g.IsEndgame = false // reset endgame flag
					}
				}
			}
		} else {
			break
		}
	}
}

func (g *Game) GameLoop() {
	for {
		g.PlayerTurn("action")
		if g.IsEndgame {
			// End the game once the last player has finished their turn
			if g.CurrentPlayerIdx == len(g.Players) {
				break
			}
		}
		g.CurrentPlayerIdx = (g.CurrentPlayerIdx + 1) % len(g.Players)
		g.CurrentTurn++
	}
}

func (g *Game) GetScore() {
	gameScore := make(map[string]int)
	for _, player := range g.Players {
		gameScore[player.PlayerName] = player.TallyScore()
	}
	formatted_score, _ := json.Marshal(gameScore)
	fmt.Println("Game Score:", string(formatted_score))
}
