package utils

func Opt[T any](isSet bool, value T) *T {
	if !isSet {
		return nil
	}
	return &value
}
