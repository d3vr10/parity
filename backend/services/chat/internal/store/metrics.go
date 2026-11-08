package store

import "sync/atomic"

var (
	duplicateEventIgnoredTotal atomic.Uint64
	contactsCreatedTotal       atomic.Uint64
	contactsRemovedTotal       atomic.Uint64
	chatsClearedTotal          atomic.Uint64
	inviteCreatedTotal         atomic.Uint64
	invitePreviewedTotal       atomic.Uint64
	invitePreviewRejectedTotal atomic.Uint64
	inviteRedeemedTotal        atomic.Uint64
	inviteRedeemRejectedTotal  atomic.Uint64
	inviteSignupAuthTotal      atomic.Uint64
	inviteSignupAuthRejected   atomic.Uint64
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
	inviteCreatedTotal.Store(0)
	invitePreviewedTotal.Store(0)
	invitePreviewRejectedTotal.Store(0)
	inviteRedeemedTotal.Store(0)
	inviteRedeemRejectedTotal.Store(0)
	inviteSignupAuthTotal.Store(0)
	inviteSignupAuthRejected.Store(0)
}

func incDuplicateEventIgnored() { duplicateEventIgnoredTotal.Add(1) }

func incContactsCreated() { contactsCreatedTotal.Add(1) }

func incContactsRemoved() { contactsRemovedTotal.Add(1) }

func incChatsCleared() { chatsClearedTotal.Add(1) }

func incInviteCreated() { inviteCreatedTotal.Add(1) }

func incInvitePreviewed() { invitePreviewedTotal.Add(1) }

func incInvitePreviewRejected() { invitePreviewRejectedTotal.Add(1) }

func incInviteRedeemed() { inviteRedeemedTotal.Add(1) }

func incInviteRedeemRejected() { inviteRedeemRejectedTotal.Add(1) }

func incInviteSignupAuthorized() { inviteSignupAuthTotal.Add(1) }

func incInviteSignupAuthRejected() { inviteSignupAuthRejected.Add(1) }
