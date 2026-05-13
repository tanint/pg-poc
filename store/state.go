package store

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

const stateFile = "state.json"

// Charge represents a stored charge record.
type Charge struct {
	ID        string    `json:"id"`
	Amount    int       `json:"amount"`
	Type      string    `json:"type"` // "CIT" or "MIT"
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// State holds persisted POC state.
type State struct {
	CustomerID    string   `json:"customer_id"`
	FirstChargeID string   `json:"first_charge_id"`
	Charges       []Charge `json:"charges"`
}

// Store manages state persistence.
type Store struct {
	mu    sync.RWMutex
	state State
}

func New() *Store {
	s := &Store{}
	s.load()
	return s
}

func (s *Store) GetState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *Store) GetCustomerID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.CustomerID
}

func (s *Store) SetCustomerID(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.CustomerID = id
	return s.save()
}

func (s *Store) AddCharge(c Charge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Charges = append(s.state.Charges, c)
	return s.save()
}

func (s *Store) GetCharges() []Charge {
	s.mu.RLock()
	defer s.mu.RUnlock()
	charges := make([]Charge, len(s.state.Charges))
	copy(charges, s.state.Charges)
	return charges
}

// FirstCITChargeID returns the stored first CIT charge ID.
func (s *Store) FirstCITChargeID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.FirstChargeID
}

// SetFirstCITChargeID stores the first CIT charge ID (only sets if not already set).
func (s *Store) SetFirstCITChargeID(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.FirstChargeID != "" {
		return nil // Already set, don't overwrite
	}
	s.state.FirstChargeID = id
	return s.save()
}

// UpdateChargeStatus updates the status of a charge by ID.
func (s *Store) UpdateChargeStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, c := range s.state.Charges {
		if c.ID == id {
			s.state.Charges[i].Status = status
			return s.save()
		}
	}
	return nil
}

func (s *Store) load() {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return // No state file yet, start fresh
	}
	json.Unmarshal(data, &s.state)
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile, data, 0644)
}
