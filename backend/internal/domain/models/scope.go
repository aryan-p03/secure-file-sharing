package models

type Scope string

const (
	ScopeOwned            Scope = "owned"
	ScopeSharedWithMe     Scope = "shared_with_me"
	ScopeSharedWithOthers Scope = "shared_with_others"
	ScopeDeleted          Scope = "deleted"
)

func (s Scope) IsValid() bool {
	switch s {
	case ScopeOwned, ScopeSharedWithMe, ScopeSharedWithOthers, ScopeDeleted:
		return true
	default:
		return false
	}
}

func (s Scope) String() string {
	return string(s)
}
