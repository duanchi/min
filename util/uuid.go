package util

import "uuid"

func GenerateUUID() uuid.UUID {
	return uuid.NewV4()
}

func IsUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
