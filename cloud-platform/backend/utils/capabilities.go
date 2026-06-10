package utils

import (
	"encoding/json"
	"strings"
)

const (
	CapabilityChat            = "chat"
	CapabilityImageGeneration = "image_generation"
	CapabilityVideoGeneration = "video_generation"
	CapabilityVision          = "vision"
)

func ParseCapabilities(raw string) []string {
	var caps []string
	if raw != "" && json.Unmarshal([]byte(raw), &caps) == nil {
		return caps
	}
	if raw != "" {
		for _, item := range strings.Split(raw, ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				caps = append(caps, item)
			}
		}
	}
	return caps
}

func HasCapability(raw, capability string) bool {
	for _, cap := range ParseCapabilities(raw) {
		if cap == capability {
			return true
		}
	}
	return false
}

func InferCapabilities(modelName string) string {
	name := strings.ToLower(modelName)
	caps := []string{CapabilityChat}
	if strings.Contains(name, "image") || strings.Contains(name, "dall") || strings.Contains(name, "flux") || strings.Contains(name, "stable") || strings.Contains(name, "mj") {
		caps = append(caps, CapabilityImageGeneration)
	}
	if strings.Contains(name, "vision") || strings.Contains(name, "vl") || strings.Contains(name, "4o") {
		caps = append(caps, CapabilityVision)
	}
	if strings.Contains(name, "video") || strings.Contains(name, "kling") || strings.Contains(name, "veo") || strings.Contains(name, "runway") {
		caps = append(caps, CapabilityVideoGeneration)
	}
	data, _ := json.Marshal(caps)
	return string(data)
}

func InferCapabilitiesWithCategory(modelName, categoryCode string) string {
	caps := ParseCapabilities(InferCapabilities(modelName))
	add := func(capability string) {
		for _, cap := range caps {
			if cap == capability {
				return
			}
		}
		caps = append(caps, capability)
	}
	switch categoryCode {
	case "chat":
		add(CapabilityChat)
	case "image":
		add(CapabilityImageGeneration)
	case "video":
		add(CapabilityVideoGeneration)
	}
	data, _ := json.Marshal(caps)
	return string(data)
}
