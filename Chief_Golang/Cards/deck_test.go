package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {
	cards := newDeck()
	// Check The Length For The Deck Must 16

	if len(cards) != 16 {
		t.Errorf("Cards Must Have 16, But Only Got %d", len(cards))
	}

	// Check For The First And Last Index
	if cards[0] != "Ace of Spades" {
		t.Errorf("The First Index of Deck Must 'Ace of Spades', But %s", cards[0])
	}

	if cards[len(cards)-1] != "Four of Clubs" {
		t.Errorf("The Last Index of Deck Must 'Four of Clubs', But %s", cards[len(cards)-1])
	}
}

func TestSaveAndLoadDeckFile(t *testing.T) {
	// Remove Every Test File Named "_deckTesting"
	os.Remove("_deckTesting")

	// Try Create a Deck Cards
	cards := newDeck()

	// Try to Save Into a File
	cards.saveToFile("_deckTesting")

	// Try to Load The File
	loadedDeck := loadToFile("_deckTesting")

	// Check Length of Data
	if len(loadedDeck) != 16 {
		t.Errorf("Cards Must Have 16, But Only Got %d", len(loadedDeck))
	}

	// Remove Every Test File Named "_deckTesting"
	os.Remove("_deckTesting")
}
