package store

import (
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/google/uuid"
)

// Viewport maps canonical A/B state to viewer-relative ServerMediaState.
func ViewportMediaState(c Call, viewer uuid.UUID, m MediaState) *callsv1.ServerMediaState {
	aSend, aRecv, bSend, bRecv := m.ASend, m.ARecv, m.BSend, m.BRecv
	if viewer == c.UserB {
		aSend, aRecv, bSend, bRecv = bSend, bRecv, aSend, aRecv
	}
	mySend, myRecv := aSend, aRecv
	partnerSend, partnerRecv := bSend, bRecv
	effOut := mySend
	if partnerRecv < effOut {
		effOut = partnerRecv
	}
	effIn := partnerSend
	if myRecv < effIn {
		effIn = myRecv
	}
	return &callsv1.ServerMediaState{
		Version:      int32(m.Version),
		MySend:       int32(mySend),
		MyRecv:       int32(myRecv),
		PartnerSend:  int32(partnerSend),
		PartnerRecv:  int32(partnerRecv),
		EffectiveOut: int32(effOut),
		EffectiveIn:  int32(effIn),
	}
}
