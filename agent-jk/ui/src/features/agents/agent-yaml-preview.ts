import type { AgentCreate } from '../../shared/api/client';

const keys = [
  'name', 'type', 'display_name', 'description', 'model', 'ward', 'ward_default', 'folder',
  'prompt_kind', 'tools', 'mcps', 'skills', 'alaya_enabled', 'memory_recall', 'memory_recall_limit',
  'compaction', 'max_steps', 'max_parallel', 'allowed_subagents', 'ward_prompt', 'system_prompt',
] as const satisfies readonly (keyof AgentCreate)[];

function scalar(value: string | number | boolean): string {
  if (typeof value !== 'string') return String(value);
  // Keep ordinary prose readable. Quote anything that could be parsed as a
  // non-string or affect the document structure.
  if (/^[A-Za-z][A-Za-z0-9 ._-]*$/.test(value) && value === value.trim()
      && !/^(null|true|false|yes|no|on|off|y|n)$/i.test(value)) return value;
  return JSON.stringify(value).replace(/[\u007f-\u009f\u2028\u2029\ufeff]/g, (char) =>
    '\\u' + char.charCodeAt(0).toString(16).padStart(4, '0'));
}

export function agentYamlPreview(draft: AgentCreate) {
  return keys.flatMap((key) => {
    const value = draft[key];
    if (value === undefined || value === '' || value === 0) return [];
    if (Array.isArray(value)) {
      return value.length
        ? [{ key, value: '', body: value.map((item) => '  - ' + scalar(item)).join('\n') }]
        : [{ key, value: ' []', body: '' }];
    }
    if (key === 'system_prompt' && typeof value === 'string' && value.includes('\n')
        && /^[^\s]/.test(value) && !value.endsWith('\n') && !/[\u0000-\u0009\u000b-\u001f\u007f-\u009f\u2028\u2029\ufeff]/.test(value)) {
      return [{ key, value: ' |-', body: value.split('\n').map((line) => '  ' + line).join('\n') }];
    }
    return [{ key, value: ' ' + scalar(value), body: '' }];
  });
}
