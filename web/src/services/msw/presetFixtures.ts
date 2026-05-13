import type { PresetSummary, PresetPreviewResponse, PresetStartResponse } from '@/types';

// ─── Preset catalog fixtures ────────────────────────────────────────────────

const invoiceAuditParams: PresetSummary['parameters'] = [
  {
    name: 'task',
    label: 'Task',
    type: 'textarea',
    required: true,
    default: 'Find overdue invoices above $500 and draft next actions for account managers.',
    placeholder: 'Describe what the agent should do...',
  },
  {
    name: 'minimum_amount_cents',
    label: 'Minimum amount',
    type: 'number',
    required: false,
    default: 50000,
    min: 0,
    description: 'Only flag invoices above this amount (in cents).',
  },
  {
    name: 'include_email_drafts',
    label: 'Include email drafts',
    type: 'boolean',
    required: false,
    default: true,
  },
  {
    name: 'tone',
    label: 'Tone',
    type: 'select',
    required: false,
    default: 'professional',
    options: [
      { value: 'professional', label: 'Professional' },
      { value: 'friendly', label: 'Friendly' },
      { value: 'urgent', label: 'Urgent' },
    ],
  },
];

const supportTriageParams: PresetSummary['parameters'] = [
  {
    name: 'task',
    label: 'Task',
    type: 'textarea',
    required: true,
    default: 'Categorize open support tickets by urgency and suggest priority order.',
    placeholder: 'Describe what the agent should do...',
  },
  {
    name: 'max_tickets',
    label: 'Max tickets to triage',
    type: 'number',
    required: false,
    default: 50,
    min: 1,
    max: 500,
  },
  {
    name: 'auto_close_resolved',
    label: 'Auto-close resolved tickets',
    type: 'boolean',
    required: false,
    default: false,
  },
];

const inventoryReorderParams: PresetSummary['parameters'] = [
  {
    name: 'task',
    label: 'Task',
    type: 'textarea',
    required: true,
    default: 'Identify products below reorder threshold and generate purchase orders.',
    placeholder: 'Describe what the agent should do...',
  },
  {
    name: 'reorder_threshold',
    label: 'Reorder threshold (units)',
    type: 'number',
    required: false,
    default: 10,
    min: 0,
  },
  {
    name: 'supplier_preference',
    label: 'Preferred supplier',
    type: 'select',
    required: false,
    default: 'any',
    options: [
      { value: 'any', label: 'Any supplier' },
      { value: 'local', label: 'Local suppliers only' },
      { value: 'cheapest', label: 'Cheapest bid' },
    ],
  },
];

export const presetFixtures = {
  presets: [
    {
      id: 'invoice-audit-v1',
      version: '1.0.0',
      title: 'Invoice Audit',
      summary: 'Find overdue invoices and produce collection actions.',
      category: 'finance',
      difficulty: 'medium' as const,
      estimatedRows: 120,
      parameters: invoiceAuditParams,
      outputTables: ['findings', 'recommended_actions', 'email_drafts', 'agent_notes'],
      tags: ['finance', 'accounts-receivable', 'collections'],
    },
    {
      id: 'support-triage-v1',
      version: '1.0.0',
      title: 'Support Triage',
      summary: 'Categorize and prioritize support tickets by urgency.',
      category: 'support',
      difficulty: 'easy' as const,
      estimatedRows: 80,
      parameters: supportTriageParams,
      outputTables: ['triaged_tickets', 'priority_actions', 'agent_notes'],
      tags: ['support', 'customer-service', 'triage'],
    },
    {
      id: 'inventory-reorder-v1',
      version: '1.0.0',
      title: 'Inventory Reorder',
      summary: 'Detect low-stock products and generate reorder recommendations.',
      category: 'ops',
      difficulty: 'easy' as const,
      estimatedRows: 200,
      parameters: inventoryReorderParams,
      outputTables: ['reorder_items', 'purchase_orders', 'agent_notes'],
      tags: ['ops', 'inventory', 'supply-chain'],
    },
  ] satisfies PresetSummary[],

  preview: {
    presetId: 'invoice-audit-v1',
    valid: true,
    warnings: [],
    renderedPrompt:
      'You are working with /data/input.db which contains tables: customers (25 rows), invoices (120 rows), notes (80 rows).\n\nYour task: Find overdue invoices above $500 and draft next actions for account managers.\n\nWrite your findings to /data/output.db in these tables: findings, recommended_actions, email_drafts, agent_notes.',
    inputSummary: {
      tables: [
        { name: 'customers', rows: 25 },
        { name: 'invoices', rows: 120 },
        { name: 'notes', rows: 80 },
      ],
    },
    outputSummary: {
      tables: ['findings', 'recommended_actions', 'email_drafts', 'agent_notes'],
    },
  } satisfies PresetPreviewResponse,

  previewWithWarnings: {
    presetId: 'invoice-audit-v1',
    valid: true,
    warnings: ['Input DB has only 3 invoices matching the minimum amount filter.'],
    renderedPrompt:
      'You are working with /data/input.db which contains tables: customers (25 rows), invoices (3 rows).\n\nYour task: Find overdue invoices above $500 and draft next actions.',
    inputSummary: {
      tables: [
        { name: 'customers', rows: 25 },
        { name: 'invoices', rows: 3 },
      ],
    },
    outputSummary: {
      tables: ['findings', 'recommended_actions', 'email_drafts', 'agent_notes'],
    },
  } satisfies PresetPreviewResponse,

  previewInvalid: {
    presetId: 'invoice-audit-v1',
    valid: false,
    warnings: ['Task is required.'],
    renderedPrompt: '',
    inputSummary: { tables: [] },
    outputSummary: { tables: [] },
  } satisfies PresetPreviewResponse,

  startResponse: {
    sessionId: 'run_20260513_invoice_audit',
    runId: 'run_20260513_invoice_audit',
    accepted: true,
    status: 'starting',
    preset: {
      id: 'invoice-audit-v1',
      version: '1.0.0',
      inputDbPath: '.claw-runs/preset-runs/run_20260513_invoice_audit/input.db',
      outputDbPath: '.claw-runs/preset-runs/run_20260513_invoice_audit/output.db',
    },
  } satisfies PresetStartResponse,
};
