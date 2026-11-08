package sdp

import "testing"

func TestRejectVideoWhenRecvText(t *testing.T) {
	sdp := `v=0
o=- 0 0 IN IP4 127.0.0.1
s=-
t=0 0
m=audio 9 UDP/TLS/RTP/SAVPF 111
a=sendrecv
m=video 9 UDP/TLS/RTP/SAVPF 96
a=sendrecv
`
	if !ShouldRejectRemoteSDP(sdp, 1) {
		t.Fatal("expected reject for text recv with active video")
	}
}

func TestAllowVoiceOnlyRemoteWhenRecvVoice(t *testing.T) {
	sdp := `v=0
o=- 0 0 IN IP4 127.0.0.1
s=-
t=0 0
m=audio 9 UDP/TLS/RTP/SAVPF 111
a=sendrecv
`
	if ShouldRejectRemoteSDP(sdp, 2) {
		t.Fatal("unexpected reject for voice-allowed recv")
	}
}

func TestRejectAudioWhenRecvText(t *testing.T) {
	sdp := `v=0
m=audio 9 UDP/TLS/RTP/SAVPF 111
a=sendrecv
`
	if !ShouldRejectRemoteSDP(sdp, 1) {
		t.Fatal("expected reject active audio when recv is text only")
	}
}

func TestInactiveVideoNotRejected(t *testing.T) {
	sdp := `v=0
m=video 0 UDP/TLS/RTP/SAVPF 96
`
	if ShouldRejectRemoteSDP(sdp, 1) {
		t.Fatal("port 0 should not count as active video")
	}
}
