package store

import "sync/atomic"

var (
	duplicateEventIgnoredTotal atomic.Uint64
	contactsCreatedTotal       atomic.Uint64
)

func DuplicateEventIgnoredTotal() uint64 { return duplicateEventIgnoredTotal.Load() }

func ContactsCreatedTotal() uint64 { return contactsCreatedTotal.Load() }

func ResetMetricsForTest() {
	duplicateEventIgnoredTotal.Store(0)
	contactsCreatedTotal.Store(0)
}

func incDuplicateEventIgnored() { duplicateEventIgnoredTotal.Add(1) }

func incContactsCreated() { contactsCreatedTotal.Add(1) }
