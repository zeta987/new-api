package zhipu_4v

import "github.com/QuantumNous/new-api/relaykit/relayconvert/reasoning"

var ModelList = append([]string{
	"glm-4", "glm-4v", "glm-3-turbo", "glm-4-alltools", "glm-4-plus", "glm-4-0520", "glm-4-air", "glm-4-airx", "glm-4-long", "glm-4-flash", "glm-4v-plus", "glm-4.6", "glm-4.6v", "glm-4.7", "glm-4.7-flash", "glm-5",
	"glm-5.2", "glm-5.2-none", "glm-5.2-high", "glm-5.2-max",
	"glm-5.3", "glm-5.3-low", "glm-5.3-high", "glm-5.3-max",
	"glm-5.3-flash", "glm-5.3-flash-low", "glm-5.3-flash-high", "glm-5.3-flash-max",
}, reasoning.EffortSuffixModelNames("glm-5.4")...)

var ChannelName = "zhipu_4v"
