// Pure form state and payload builder for the Agents Hub (Create & Configure).
// Exposes only runtime-enforced fields from 42-agent-management and preserves
// tri-state `tools` and `mcps` (`all` -> omitted, `none` -> [], `custom` -> list).
import type { AgentCreate, AgentDetail, AgentUpdate } from '../../shared/api/client';

export type WorkspaceMode = 'none' | 'ward' | 'folder';
export type AllowlistMode = 'all' | 'none' | 'custom';

export interface AgentFormState {
  name: string;
  displayName: string;
  description: string;
  workspaceMode: WorkspaceMode;
  ward: string;
  folder: string;
  model: string;
  promptKind: string;
  toolsMode: AllowlistMode;
  toolsCSV: string;
  mcpsMode: AllowlistMode;
  mcpsCSV: string;
  skills: boolean;
  memoryRecall: boolean;
  /** The numeric fields hold `number | null`, never a string: Svelte 5 coerces
   * `bind:value` on `<input type="number">`, so a cleared field is `null`. */
  memoryRecallLimit: number | null;
  compaction: string;
  maxSteps: number | null;
  maxParallel: number | null;
  allowedSubagentsCSV: string;
  systemPrompt: string;
}

export function emptyAgentForm(): AgentFormState {
  return {
    name: '',
    displayName: '',
    description: '',
    workspaceMode: 'none',
    ward: '',
    folder: '',
    model: '',
    promptKind: '',
    toolsMode: 'all',
    toolsCSV: '',
    mcpsMode: 'all',
    mcpsCSV: '',
    skills: true,
    memoryRecall: true,
    memoryRecallLimit: 8,
    compaction: '',
    maxSteps: null,
    maxParallel: null,
    allowedSubagentsCSV: '',
    systemPrompt: '',
  };
}

export function formFromDetail(d: AgentDetail): AgentFormState {
  const workspaceMode: WorkspaceMode = d.ward ? 'ward' : d.folder ? 'folder' : 'none';
  const toolsMode: AllowlistMode = d.tools === undefined ? 'all' : d.tools.length === 0 ? 'none' : 'custom';
  const mcpsMode: AllowlistMode = d.mcps === undefined ? 'all' : d.mcps.length === 0 ? 'none' : 'custom';
  return {
    name: d.name,
    displayName: d.display_name ?? '',
    description: d.description ?? '',
    workspaceMode,
    ward: d.ward ?? '',
    folder: d.folder ?? '',
    model: d.model ?? '',
    promptKind: d.prompt_kind ?? '',
    toolsMode,
    toolsCSV: d.tools?.join(', ') ?? '',
    mcpsMode,
    mcpsCSV: d.mcps?.join(', ') ?? '',
    skills: d.skills,
    memoryRecall: d.memory_recall,
    memoryRecallLimit: d.memory_recall_limit ?? 8,
    compaction: d.compaction ?? '',
    maxSteps: d.max_steps ?? null,
    maxParallel: d.max_parallel ?? null,
    allowedSubagentsCSV: d.allowed_subagents?.join(', ') ?? '',
    systemPrompt: d.system_prompt ?? '',
  };
}

function splitCSV(raw: string): string[] {
  return raw.split(',').map((s) => s.trim()).filter(Boolean);
}

/** Read a numeric form field: the value is a number, or null when the user
 * cleared it (Svelte 5's coercion on `<input type="number">`). */
function parseOptInt(raw: number | null, label: string, min: number, max: number): { value?: number; error?: string } {
  if (raw === null || raw === undefined) return {};
  if (typeof raw !== 'number' || !Number.isFinite(raw) || !Number.isInteger(raw) || raw < min || raw > max) {
    return { error: `${label} must be an integer between ${min} and ${max}.` };
  }
  return { value: raw };
}

function buildAllowlist(mode: AllowlistMode, csv: string): string[] | undefined {
  if (mode === 'all') return undefined;
  if (mode === 'none') return [];
  return splitCSV(csv);
}

export function buildAgentPayload(state: AgentFormState, isCreate: boolean): { create?: AgentCreate; update?: AgentUpdate; error?: string } {
  const name = state.name.trim();
  if (isCreate && !/^[a-z][a-z0-9-]{0,63}$/.test(name)) {
    return { error: 'Name must start with a lowercase letter and use only a–z, 0–9, and hyphens (max 64 chars).' };
  }
  if (state.workspaceMode === 'ward' && !state.ward.trim()) {
    return { error: 'Select or enter a ward name, or choose None / Folder.' };
  }
  if (state.workspaceMode === 'folder' && !state.folder.trim()) {
    return { error: 'Enter an absolute or ~/ folder path outside ~/.zbot.' };
  }
  const steps = parseOptInt(state.maxSteps, 'Max steps', 0, 96);
  if (steps.error) return { error: steps.error };
  const parallel = parseOptInt(state.maxParallel, 'Max parallel', 0, 16);
  if (parallel.error) return { error: parallel.error };
  const recallLimit = parseOptInt(state.memoryRecallLimit, 'Memory recall limit', 0, 64);
  if (recallLimit.error) return { error: recallLimit.error };

  const base: AgentUpdate = {
    skills: state.skills,
    memory_recall: state.memoryRecall,
    system_prompt: state.systemPrompt,
  };
  if (state.displayName.trim()) base.display_name = state.displayName.trim();
  if (state.description.trim()) base.description = state.description.trim();
  if (state.workspaceMode === 'ward') base.ward = state.ward.trim();
  if (state.workspaceMode === 'folder') base.folder = state.folder.trim();
  if (state.model.trim()) base.model = state.model.trim();
  if (state.promptKind.trim()) base.prompt_kind = state.promptKind.trim();
  if (state.compaction.trim()) base.compaction = state.compaction.trim();
  const tools = buildAllowlist(state.toolsMode, state.toolsCSV);
  if (tools !== undefined) base.tools = tools;
  const mcps = buildAllowlist(state.mcpsMode, state.mcpsCSV);
  if (mcps !== undefined) base.mcps = mcps;
  if (steps.value !== undefined && steps.value > 0) base.max_steps = steps.value;
  if (parallel.value !== undefined && parallel.value > 0) base.max_parallel = parallel.value;
  if (recallLimit.value !== undefined) base.memory_recall_limit = recallLimit.value;
  const subs = splitCSV(state.allowedSubagentsCSV);
  if (subs.length > 0) base.allowed_subagents = subs;

  if (isCreate) return { create: { name, ...base } };
  return { update: base };
}
