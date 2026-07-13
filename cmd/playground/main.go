package main

import (
	"fmt"
	"github.com/troemmanuel/wallet-event/internal/wallet"
	"log"
)

func main() {
	store := wallet.NewMemoryStore()

	w := wallet.New("w-1", "user-1", "EUR")
	if err := store.Create(w); err != nil {
		log.Fatal(err)
	}

	if err := w.Credit(1000); err != nil { // 10.00 EUR
		log.Fatal(err)
	}

	if err := w.Debit(300); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Solde de %s: %d %s\n", w.ID, w.Balance, w.Currency)

	if err := w.Debit(10000); err != nil {
		fmt.Println("Erreur attendue (solde insuffisant):", err)
	}
}
