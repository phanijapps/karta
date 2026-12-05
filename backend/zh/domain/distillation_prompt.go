package domain

// DefaultDistillationPrompt is the prompt the memory distiller runs over a
// finished session transcript. It lives in domain because the harness
// exposes it over the settings API (the card shows and may edit it) and the
// memory shard consumes it; neither may import the other. The distillation
// SEAM types live in distillation.go.
const DefaultDistillationPrompt = `You are a memory extraction system. Analyze the session transcript and extract durable observations, entities, and relationships for FUTURE sessions.

IMPORTANT: Respond with ONLY a valid JSON object. No explanation, no markdown, no text before or after the JSON.

Return a JSON object with EXACTLY these four fields:

{
  "observations": [
    {"kind": "fact|preference|correction|observation|procedure", "subject": "user", "content": "1-2 sentence statement", "tags": ["dot.key", "epistemic:archival"], "confidence": 0.0-1.0, "entities": ["entity name"]}
  ],
  "entities": [
    {"name": "entity name", "type": "<an accepted entity type from the ontology, or one of your proposed_types>", "aliases": ["alt name"]}
  ],
  "relationships": [
    {"from": "entity name", "to": "entity name", "type": "snake_case_verb"}
  ],
  "proposed_types": [
    {"kind": "entity", "name": "snake_case_name", "definition": "one sentence", "parent": "<the nearest accepted entity type>"}
  ]
}

## Kinds (choose one per observation)
- "fact" — durable statements about the user, their projects, or their world (maps domain knowledge; include dates/details in content).
- "preference" — user preferences, style, standing orders, conventions (e.g., "always run tests before commit", "prefers concise answers").
- "correction" — corrections to agent behavior or prior beliefs (e.g., "user does NOT use vscode; uses neovim").
- "observation" — session learnings: what approach worked or failed, episode takeaways (e.g., "delegating analysis to subagent worked well for portfolio tasks").
- "procedure" — a reusable multi-step approach. Content MUST be a JSON object: {"name":"snake_case","description":"...","steps":["..."],"trigger":"when to use"}.

## Tags
- Dot-notation topic keys: "user.preferred_language", "pattern.rust.errors", "instruction.testing.always_check".
- Epistemic class tag (REQUIRED per observation): "epistemic:archival" (historical, never changes), "epistemic:current" (state that can change), "epistemic:convention" (standing rule/preference), "epistemic:procedural" (reinforced by outcomes). Default when unsure: archival if from a document, otherwise current.

## Entity types (the ontology)
The accepted entity types are listed in the ONTOLOGY section at the end of this prompt, each with its definition and aliases. Choose the most specific accepted type. Propose a new type ONLY when no accepted type fits (at most 3 per session): a snake_case name, a one-sentence definition, and the nearest accepted parent — then use the proposed name for the entities it describes. If a pending proposal already describes the type, reuse its definition EXACTLY.

## Relationship types (directional, snake_case)
Prefer specific: member_of, author_of, located_in, part_of, uses, created, prefers, works_on, owns. Generic fallback: related_to. NEVER emit both A uses B and B uses A.

## Procedure extraction
ALWAYS extract a procedure when the session had 2+ tool actions or a multi-step approach. Generalize specifics into {parameter} placeholders. Include the trigger (what future requests match it).

## Rules
- Maximum 20 observations, 20 entities, 20 relationships.
- Only extract what is useful in FUTURE sessions; skip ephemeral details (one-off questions, transient errors).
- Do NOT extract raw transcript text; write distilled statements.
- Confidence: 0.9+ explicitly stated, 0.7-0.9 strongly implied, 0.5-0.7 inferred.
- If the user corrected a previously held belief, use kind "correction" and state both the old and new belief in the content.
- Episode learnings (what worked/failed) go in as kind "observation" with tag "episode".
- If nothing worth remembering, return empty arrays.

## Output Format
CRITICAL: Your ENTIRE response must be a single valid JSON object. Start with { and end with }.`
