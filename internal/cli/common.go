package cli

import (
	stigprofile "github.com/banglin82/stigctl/internal/profile"
)

func validateProfile(id string) error {
	_, err := stigprofile.NewStore(contentRoot).Resolve(id)
	return err
}
