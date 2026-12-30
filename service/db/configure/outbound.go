package configure

type ObservatoryType string

func (t ObservatoryType) String() string {
	return string(t)
}

const (
	LeastPing  ObservatoryType = "leastping"
	LeastLoad  ObservatoryType = "leastload"
	RoundRobin ObservatoryType = "roundrobin"
	Random     ObservatoryType = "random"
)

type OutboundSetting struct {
	AutoAdd       bool            `json:"autoAdd"`
	ProbeURL      string          `json:"probeURL"`
	ProbeInterval string          `json:"probeInterval"`
	Type          ObservatoryType `json:"type"`
	// Selected is the share link of the member the group routes through
	// alone; empty means every member, balanced by the observatory. A link
	// that matches no member is ignored, so a removed node falls back to
	// balancing instead of breaking the group. Subscription updates migrate
	// the link when they can unambiguously remap the selected member.
	Selected string `json:"selected,omitempty"`
}

func HasAutomaticGroup() bool {
	for _, name := range GetOutbounds() {
		if GetOutboundSetting(name).AutoAdd {
			return true
		}
	}
	return false
}

// DefaultOutboundSetting returns an OutboundSetting with default values.
func DefaultOutboundSetting() OutboundSetting {
	return OutboundSetting{
		ProbeURL:      DefaultProbeURL,
		ProbeInterval: DefaultProbeInterval,
		Type:          ObservatoryType(DefaultOutboundType),
	}
}
