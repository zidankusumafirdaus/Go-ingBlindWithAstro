package validators

import "errors"

func PostID(id string) error {
	if id == "" {
		return errors.New("id kosong")
	}
	return nil
}
