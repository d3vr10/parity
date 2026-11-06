package store

import "sync/atomic"

var usernameConflictsTotal atomic.Uint64

func UsernameConflictsTotal() uint64 { return usernameConflictsTotal.Load() }

func ResetMetricsForTest() { usernameConflictsTotal.Store(0) }

func incUsernameConflicts() { usernameConflictsTotal.Add(1) }
