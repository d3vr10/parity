package store

import "sync/atomic"

var (
	duplicateEventIgnoredTotal atomic.Uint64
	contactsCreatedTotal       atomic.Uint64
	contactsRemovedTotal       atomic.Uint64
	chatsClearedTotal          atomic.Uint64
)

func DuplicateEventIgnoredTotal() uint64 { return duplicateEventIgnoredTotal.Load() }

func ContactsCreatedTotal() uint64 { return contactsCreatedTotal.Load() }

func ContactsRemovedTotal() uint64 { return contactsRemovedTotal.Load() }

func ChatsClearedTotal() uint64 { return chatsClearedTotal.Load() }

func ResetMetricsForTest() {
	duplicateEventIgnoredTotal.Store(0)
	contactsCreatedTotal.Store(0)
	contactsRemovedTotal.Store(0)
	chatsClearedTotal.Store(0)
}

func incDuplicateEventIgnored() { duplicateEventIgnoredTotal.Add(1) }

func incContactsCreated() { contactsCreatedTotal.Add(1) }

func incContactsRemoved() { contactsRemovedTotal.Add(1) }

func incChatsCleared() { chatsClearedTotal.Add(1) }
