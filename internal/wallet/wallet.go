package wallet

import "errors"

// Erreurs métier du module wallet.
// Les déclarer comme variables permet de les comparer avec errors.Is()
// dans le code appelant (handlers HTTP, tests...).

var (
	ErrInvalidAmount     = errors.New("wallet : amount must be positive")
	ErrInsufficientFound = errors.New("wallet: insufficient found")
	ErrWalletNotActive   = errors.New("wallet : wallet is not active")
)

type Status string

const (
	StatusActive  Status = "active"
	StatusBlocked Status = "blocked"
	StatusClosed  Status = "closed"
)

type Wallet struct {
	ID       string
	OwnerID  string
	Balance  int64
	Currency string
	Status   Status
}

// Creer un wallet vide.
func New(id, ownerId, currency string) *Wallet {
	return &Wallet{
		ID:       id,
		OwnerID:  ownerId,
		Balance:  0,
		Currency: currency,
		Status:   StatusActive,
	}
}

// Credit et Debit ont un pointer receiver (*Wallet) car elles modifient
// l'état du wallet. Avec un value receiver (w Wallet), elles ne modifieraient
// qu'une copie locale et l'appelant ne verrait jamais le changement.
func (w *Wallet) Credit(amount int64) error {
	if amount < 0 {
		return ErrInvalidAmount
	}
	if w.Status != StatusActive {
		return ErrWalletNotActive
	}
	w.Balance += amount
	return nil
}

func (w *Wallet) Debit(amount int64) error {
	if amount < 0 {
		return ErrInvalidAmount
	}

	if w.Status != StatusActive {
		return ErrWalletNotActive
	}

	if w.Balance < amount {
		return ErrInsufficientFound
	}
	w.Balance -= amount
	return nil
}
