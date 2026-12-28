package main

// What the hooks on an agent launch do differently for a launch of Codex CLI (trysm-codex-17). There the
// agents of the product are <brand>-<role>, the files that the setup installs, and a skill is named $<brand>:<name>.

import (
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/hookwire"
)

// calledAgent is the agent a call launches as agentRole and pluginAgentRole read it: for a launch of Codex,
// <brand>-<role> is read as <brand>:<role>, and a name of that second form is no agent of the product.
func calledAgent(call hookwire.AgentCall) string {
	if call.Spawn == nil {
		return call.SubagentType
	}
	if role, ours := strings.CutPrefix(call.SubagentType, brand.Name+"-"); ours && role != "" {
		return brand.Name + ":" + role
	}
	if strings.HasPrefix(call.SubagentType, brand.Name+":") {
		return ""
	}
	return call.SubagentType
}

// spawnWording is a denial of the builder guard as a user of Codex reads it.
func spawnWording(message string) string {
	return strings.NewReplacer("/"+brand.Name+":", "$"+brand.Name+":", "the Agent call ", "the agent launch ").Replace(message)
}

// unreadableBriefWarning is what the user is told when the guard lets through a launch whose brief it could
// not read (trysm-codex-8).
const unreadableBriefWarning = brand.Name + " builder guard: the guard could not read the brief of this launch, " +
	"which is encrypted or one unbroken word, so " + brand.Name + "-builder was launched unchecked; the builder " +
	`stops by itself when its brief has no "Spec:" line.`
