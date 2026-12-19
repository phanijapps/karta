package providers

import (
	"errors"
	"os"
)

func (s *Store) restoreAccountNames(accountNames []string) error {
	for _, name := range accountNames {
		if !ValidManagedName(name) {
			return errors.New("providers: invalid reserved account name")
		}
		if _, exists := s.reservedAccounts[name]; exists {
			return ErrNameExists
		}
		s.reservedAccounts[name] = true
	}
	return nil
}

// nameOccupiedLocked includes registrations that are not eligible for inference.
func (s *Store) nameOccupiedLocked(name string) bool {
	_, provider := s.snap.Load().byName[name]
	_, account := s.reservedAccounts[name]
	return provider || account
}

// ReserveAccountName claims a new registration's provider name before any
// credential or manifest write. It is serialized with ordinary CRUD and reload.
func (s *Store) ReserveAccountName(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !ValidManagedName(name) {
		return errors.New("providers: invalid reserved account name")
	}
	if s.nameOccupiedLocked(name) {
		return ErrNameExists
	}
	if _, err := os.Lstat(providerFilePath(s.dir, name)); err == nil {
		return ErrNameExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(s.snap.Load().names)+len(s.reservedAccounts) >= maxProviders {
		return ErrCapacity
	}
	s.reservedAccounts[name] = false
	return nil
}

// CommitAccountName makes a staged reservation permanent.
func (s *Store) CommitAccountName(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.reservedAccounts[name]; exists {
		s.reservedAccounts[name] = true
	}
}

// ReleaseAccountName rolls back a reservation only when registration has not
// been published. Published registrations retain their names even on sign-out.
func (s *Store) ReleaseAccountName(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if durable, exists := s.reservedAccounts[name]; exists && !durable {
		delete(s.reservedAccounts, name)
	}
}

func removeName(names []string, name string) []string {
	for i, n := range names {
		if n == name {
			return append(names[:i], names[i+1:]...)
		}
	}
	return names
}
