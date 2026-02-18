package models

type FileScope string

const (
	FileScopeOwned        FileScope = "owned"
	FileScopeSharedWithMe FileScope = "shared_with_me"
)

func (s FileScope) IsValid() bool {
	switch s {
	case FileScopeOwned, FileScopeSharedWithMe:
		return true
	default:
		return false
	}
}

func (s FileScope) String() string {
	return string(s)
}
