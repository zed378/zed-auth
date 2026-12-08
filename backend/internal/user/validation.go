package user

// ValidateEmail applies the Management API invitation email rules.
func ValidateEmail(raw string) (string, error) { return validEmail(raw) }
