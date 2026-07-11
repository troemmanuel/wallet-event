package wallet

import "fmt"

// MemoryStore : implémentation en mémoire, volontairement simple pour cette étape.
// Pas de mutex ici : ce store n'est PAS sûr en accès concurrent. On règle ça
// à l'étape 3 (bus d'événements + concurrence) avant de brancher de vrais
// appels HTTP simultanés. Pour l'instant on apprend structs/méthodes/erreurs.

type MemoryStore struct {
	wallets map[string]*Wallet
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		make(map[string]*Wallet),
	}
}

func (s *MemoryStore) Create(w *Wallet) error {
	if _, exists := s.wallets[w.ID]; exists {
		return fmt.Errorf("wallet %s already exits", w.ID)
	}
	s.wallets[w.ID] = w
	return nil
}

func (s *MemoryStore) FindByID(id string) (*Wallet, error) {
	w, ok := s.wallets[id]
	if !ok {
		return nil, fmt.Errorf("wallet %s not found", id)
	}
	return w, nil
}
