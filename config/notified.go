package config

// NotifiedPath is the file of the ticket deadlines already announced by a
// system notification. It sits next to the user's sources.yaml.
func NotifiedPath() (string, error) {
	return dataPath("notified.json")
}

// LoadNotified reads the deadlines already announced, keyed by the
// notification's ID; a missing file means none. Only public deadlines are
// stored, never user data.
func LoadNotified() (map[string]string, error) {
	p, err := NotifiedPath()
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := readJSON(p, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

// SaveNotified writes the deadlines already announced.
func SaveNotified(m map[string]string) error {
	p, err := NotifiedPath()
	if err != nil {
		return err
	}
	if m == nil {
		m = map[string]string{}
	}
	return writeJSON(p, m)
}
