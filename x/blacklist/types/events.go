package types

const (
	// One event is emitted for every account added to or removed from the
	// blacklist.
	EventTypeBlacklistAccount   = "blacklist_account"
	EventTypeUnblacklistAccount = "unblacklist_account"

	AttributeKeyAddress = "address"
	AttributeKeyAdmin   = "admin"
)
