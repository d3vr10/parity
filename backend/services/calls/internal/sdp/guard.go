package sdp

import (
	"strconv"
	"strings"
)

// ShouldRejectRemoteSDP returns true if remote SDP would establish receipt of
// active audio (recvLevel<2) or video (recvLevel<3). Considers m-line inactive
// (port 0) or a=inactive / a=recvonly as not sending to us.
func ShouldRejectRemoteSDP(sdp string, recvLevel int32) bool {
	if recvLevel >= 3 {
		return false
	}
	var section string
	var port int
	var portValid bool
	var recvOnly bool
	var inactive bool
	reject := false

	eval := func() {
		if !portValid || port == 0 || section == "" || inactive || recvOnly {
			return
		}
		switch section {
		case "video":
			if recvLevel < 3 {
				reject = true
			}
		case "audio":
			if recvLevel < 2 {
				reject = true
			}
		}
	}

	for _, raw := range strings.Split(sdp, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "m=") {
			eval()
			if reject {
				return true
			}
			section = ""
			portValid = false
			port = 0
			recvOnly = false
			inactive = false
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}
			section = strings.TrimPrefix(parts[0], "m=")
			if p, err := strconv.Atoi(parts[1]); err == nil {
				port = p
				portValid = true
			}
			continue
		}
		if section == "" {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "a=inactive"):
			inactive = true
		case strings.HasPrefix(lower, "a=recvonly"):
			recvOnly = true
		}
	}
	eval()
	return reject
}
