package config

// PinsPath is the file of the artists pinned to the top of the artists
// page. It sits next to the user's sources.yaml.
func PinsPath() (string, error) {
	return dataPath("pins.json")
}

// LoadPins reads the IDs of the pinned artists; a missing file means none.
func LoadPins() ([]string, error) {
	p, err := PinsPath()
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := readJSON(p, &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

// SavePins writes the IDs of the pinned artists.
func SavePins(ids []string) error {
	p, err := PinsPath()
	if err != nil {
		return err
	}
	if ids == nil {
		ids = []string{}
	}
	return writeJSON(p, ids)
}
