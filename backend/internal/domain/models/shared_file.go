package models

import "time"

type SharedFile struct {
	File         *File
	EncryptedKey string
	SharedAt     time.Time
}
