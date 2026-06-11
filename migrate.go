package migrate

// ... existing imports ...

func (m *Migrate) run(fn func() error) error {
	if err := m.driver.Lock(); err != nil {
		return err
	}
	defer func() {
		if err := m.driver.Unlock(); err != nil {
			// Log the unlock error if necessary
		}
	}()

	return fn()
}

// ... rest of the file ...