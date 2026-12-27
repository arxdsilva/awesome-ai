package entry

import "slices"

// Audience is who an entry is for.
type Audience struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// Category groups entries of one type. The slug is part of a public URL.
type Category struct {
	Type string `json:"type"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// Everyone is the audience that stands alone.
const Everyone = "everyone"

var audiences = []Audience{
	{"developer", "Developers"},
	{"creator", "Creators"},
	{"business", "Business"},
	{"researcher", "Researchers"},
	{Everyone, "Everyone"},
}

var categories = []Category{
	{Project, "models", "Models and model providers"},
	{Project, "assistants", "Assistants and chat apps"},
	{Project, "coding-agents", "Coding agents and dev tools"},
	{Project, "agent-frameworks", "Agent frameworks and automation"},
	{Project, "mcp", "MCP servers and integrations"},
	{Project, "rag", "RAG, search and vector databases"},
	{Project, "training", "Training, fine-tuning and datasets"},
	{Project, "inference", "Inference, serving and local AI"},
	{Project, "evals", "Evals, observability and security"},
	{Project, "image-video", "Image, video and design"},
	{Project, "voice-audio", "Voice, audio and music"},
	{Project, "productivity", "Productivity, research and business"},
	{Skill, "engineering", "Engineering"},
	{Skill, "data", "Data and analysis"},
	{Skill, "writing", "Writing and content"},
	{Skill, "marketing", "Marketing and sales"},
	{Skill, "design", "Design and media"},
	{Skill, "documents", "Documents and office work"},
	{Skill, "research", "Research and learning"},
	{Skill, "security-ops", "Security and ops"},
}

// Audiences lists the audiences in display order.
func Audiences() []Audience { return slices.Clone(audiences) }

// Categories lists every category in display order, projects first.
func Categories() []Category { return slices.Clone(categories) }
