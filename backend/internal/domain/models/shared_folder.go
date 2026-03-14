package models

import "time"

type SharedFolder struct {
	Folder       *Folder
	EncryptedKey string
	SharedAt     time.Time
}
