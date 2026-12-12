package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"

	apigen "zbot/daemon/server/apigen"
	"zbot/engine/einohand/lib/registry"
)

const (
	maxAgentListItems    = 256
	maxAgentRequestBytes = 512 << 10
)

// ListAgents lists the configured agent roster (bounded to AgentList.maxItems)
// plus per-file load errors from ~/.zbot/agents/.
func (s *Server) ListAgents(w http.ResponseWriter, _ *http.Request) {
	snap := s.reg.Snapshot()
	names := make([]string, 0, len(snap.Agents))
	for name := range snap.Agents {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > maxAgentListItems {
		names = names[:maxAgentListItems]
	}
	agents := make([]apigen.Agent, 0, len(names))
	for _, name := range names {
		spec := snap.Agents[name]
		agent := apigen.Agent{
			Name: spec.Name, DisplayName: nilStrPtr(spec.DisplayName),
			Description: nilStrPtr(spec.Description), Model: nilStrPtr(spec.Model),
			MaxDepth: &spec.MaxDepth, Source: nilStrPtr(spec.Path),
			Ward: nilStrPtr(spec.Ward), Folder: nilStrPtr(spec.Folder),
			PromptKind: nilStrPtr(spec.PromptKind), Compaction: nilStrPtr(spec.Compaction),
		}
		if spec.MaxSteps > 0 {
			ms := spec.MaxSteps
			agent.MaxSteps = &ms
		}
		if spec.Tools != nil {
			tools := cloneNonNilSlice(spec.Tools)
			agent.Tools = &tools
		}
		agents = append(agents, agent)
	}
	writeJSON(w, http.StatusOK, apigen.AgentList{
		Agents:     agents,
		LoadErrors: loadErrorsView(s.reg, registry.KindAgent),
	})
}

// CreateAgent writes ~/.zbot/agents/<name>.yaml atomically and returns 201 AgentDetail.
func (s *Server) CreateAgent(w http.ResponseWriter, r *http.Request) {
	var req apigen.AgentCreate
	if !decodeBoundedJSON(w, r, maxAgentRequestBytes, &req) {
		return
	}
	spec := agentSpecFromCreate(req)
	created, err := s.reg.CreateAgent(spec)
	if err != nil {
		writeRegistryError(w, err, registry.KindAgent)
		return
	}
	writeJSON(w, http.StatusCreated, agentDetailView(created))
}

// GetAgent returns one loaded agent's full configuration and system_prompt body.
func (s *Server) GetAgent(w http.ResponseWriter, _ *http.Request, name apigen.AgentName) {
	key := strings.TrimSpace(string(name))
	if key == "" {
		writeError(w, http.StatusBadRequest, "invalid_name", "agent name is required")
		return
	}
	spec, ok := s.reg.Snapshot().Agents[key]
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "agent "+key+" does not exist")
		return
	}
	writeJSON(w, http.StatusOK, agentDetailView(spec))
}

// UpdateAgent replaces the named agent's runtime-enforced fields wholesale
// (PUT-over-PATCH semantics, immutable name, preserving legacy keys on disk).
func (s *Server) UpdateAgent(w http.ResponseWriter, r *http.Request, name apigen.AgentName) {
	key := strings.TrimSpace(string(name))
	if key == "" {
		writeError(w, http.StatusBadRequest, "invalid_name", "agent name is required")
		return
	}
	var req apigen.AgentUpdate
	if !decodeBoundedJSON(w, r, maxAgentRequestBytes, &req) {
		return
	}
	spec := agentSpecFromUpdate(key, req)
	updated, err := s.reg.UpdateAgent(key, spec)
	if err != nil {
		writeRegistryError(w, err, registry.KindAgent)
		return
	}
	writeJSON(w, http.StatusOK, agentDetailView(updated))
}

// DeleteAgent removes the named agent's YAML file on disk and returns 204.
func (s *Server) DeleteAgent(w http.ResponseWriter, _ *http.Request, name apigen.AgentName) {
	key := strings.TrimSpace(string(name))
	if key == "" {
		writeError(w, http.StatusBadRequest, "invalid_name", "agent name is required")
		return
	}
	if err := s.reg.DeleteAgent(key); err != nil {
		writeRegistryError(w, err, registry.KindAgent)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeBoundedJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeError(w, http.StatusBadRequest, "invalid_request", "request body exceeds maximum size")
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON: "+err.Error())
		return false
	}
	var trailing struct{}
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON: trailing data after request body")
		return false
	}
	return true
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func cloneNonNilSlice(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func cloneStrSlicePtr(p *[]string) []string {
	if p == nil {
		return nil
	}
	return cloneNonNilSlice(*p)
}

func agentSpecFromCreate(req apigen.AgentCreate) registry.AgentSpec {
	return registry.AgentSpec{
		Name:              req.Name,
		DisplayName:       derefStr(req.DisplayName),
		Description:       derefStr(req.Description),
		SystemPrompt:      derefStr(req.SystemPrompt),
		Model:             derefStr(req.Model),
		Ward:              derefStr(req.Ward),
		Folder:            derefStr(req.Folder),
		PromptKind:        derefStr(req.PromptKind),
		Tools:             cloneStrSlicePtr(req.Tools),
		MCPs:              cloneStrSlicePtr(req.Mcps),
		Skills:            req.Skills,
		MemoryRecall:      req.MemoryRecall,
		MemoryRecallLimit: derefInt(req.MemoryRecallLimit),
		Compaction:        derefStr(req.Compaction),
		MaxSteps:          derefInt(req.MaxSteps),
		MaxParallel:       derefInt(req.MaxParallel),
		AllowedSubagents:  cloneStrSlicePtr(req.AllowedSubagents),
	}
}

func agentSpecFromUpdate(name string, req apigen.AgentUpdate) registry.AgentSpec {
	return registry.AgentSpec{
		Name:              name,
		DisplayName:       derefStr(req.DisplayName),
		Description:       derefStr(req.Description),
		SystemPrompt:      derefStr(req.SystemPrompt),
		Model:             derefStr(req.Model),
		Ward:              derefStr(req.Ward),
		Folder:            derefStr(req.Folder),
		PromptKind:        derefStr(req.PromptKind),
		Tools:             cloneStrSlicePtr(req.Tools),
		MCPs:              cloneStrSlicePtr(req.Mcps),
		Skills:            req.Skills,
		MemoryRecall:      req.MemoryRecall,
		MemoryRecallLimit: derefInt(req.MemoryRecallLimit),
		Compaction:        derefStr(req.Compaction),
		MaxSteps:          derefInt(req.MaxSteps),
		MaxParallel:       derefInt(req.MaxParallel),
		AllowedSubagents:  cloneStrSlicePtr(req.AllowedSubagents),
	}
}

func agentDetailView(spec registry.AgentSpec) apigen.AgentDetail {
	d := apigen.AgentDetail{
		Name:              spec.Name,
		DisplayName:       nilStrPtr(spec.DisplayName),
		Description:       nilStrPtr(spec.Description),
		SystemPrompt:      spec.SystemPrompt,
		Model:             nilStrPtr(spec.Model),
		Ward:              nilStrPtr(spec.Ward),
		Folder:            nilStrPtr(spec.Folder),
		PromptKind:        nilStrPtr(spec.PromptKind),
		Skills:            spec.WantSkills(),
		MemoryRecall:      spec.WantMemoryRecall(),
		MemoryRecallLimit: spec.EffectiveMemoryRecallLimit(),
		Compaction:        nilStrPtr(spec.Compaction),
		Source:            nilStrPtr(spec.Path),
	}
	if spec.MaxSteps > 0 {
		v := spec.MaxSteps
		d.MaxSteps = &v
	}
	if spec.MaxParallel > 0 {
		v := spec.MaxParallel
		d.MaxParallel = &v
	}
	if spec.Tools != nil {
		v := cloneNonNilSlice(spec.Tools)
		d.Tools = &v
	}
	if spec.MCPs != nil {
		v := cloneNonNilSlice(spec.MCPs)
		d.Mcps = &v
	}
	if len(spec.AllowedSubagents) > 0 {
		v := cloneNonNilSlice(spec.AllowedSubagents)
		d.AllowedSubagents = &v
	}
	return d
}
