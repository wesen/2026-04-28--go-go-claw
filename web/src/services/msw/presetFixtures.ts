import { fromJson, toJson } from '@bufbuild/protobuf';
import {
  PresetListResponseSchema,
  PreviewResultSchema,
  StartPresetRunResponseSchema,
} from '@/pb/proto/claw/presets/v1/presets_pb';

const rawPresetList = {
  schemaVersion: 1,
  presets: [
    {
      schemaVersion: 1,
      id: 'invoice-audit-v1',
      version: '1.0.0',
      title: 'Invoice Audit',
      summary: 'Find overdue invoices and produce collection actions.',
      category: 'finance',
      difficulty: 'DIFFICULTY_MEDIUM',
      estimatedRows: 120,
      parameters: [
        { name: 'task', label: 'Task', type: 'PARAMETER_TYPE_TEXTAREA', required: true, defaultValue: 'Find overdue invoices above $500 and draft next actions for account managers.', placeholder: 'Describe what the agent should do...' },
        { name: 'minimum_amount_cents', label: 'Minimum amount', type: 'PARAMETER_TYPE_NUMBER', defaultValue: 50000, min: 0, help: 'Only flag invoices above this amount (in cents).' },
        { name: 'include_email_drafts', label: 'Include email drafts', type: 'PARAMETER_TYPE_BOOLEAN', defaultValue: true },
        { name: 'tone', label: 'Tone', type: 'PARAMETER_TYPE_SELECT', defaultValue: 'professional', options: [{ value: 'professional', label: 'Professional' }, { value: 'friendly', label: 'Friendly' }, { value: 'firm', label: 'Firm' }] },
      ],
      outputTables: ['findings', 'recommended_actions', 'email_drafts', 'agent_notes'],
      tags: ['finance', 'accounts-receivable', 'collections'],
    },
    {
      schemaVersion: 1,
      id: 'support-triage-v1',
      version: '1.0.0',
      title: 'Support Triage',
      summary: 'Categorize and prioritize support tickets by urgency.',
      category: 'support',
      difficulty: 'DIFFICULTY_EASY',
      estimatedRows: 80,
      parameters: [
        { name: 'task', label: 'Task', type: 'PARAMETER_TYPE_TEXTAREA', required: true, defaultValue: 'Categorize open support tickets by urgency and suggest priority order.', placeholder: 'Describe what the agent should do...' },
        { name: 'sla_hours', label: 'SLA hours', type: 'PARAMETER_TYPE_NUMBER', defaultValue: 24, min: 1, max: 168 },
        { name: 'priority_customers_only', label: 'Priority customers only', type: 'PARAMETER_TYPE_BOOLEAN', defaultValue: false },
      ],
      outputTables: ['triage_items', 'escalations', 'draft_replies'],
      tags: ['support', 'customer-service', 'triage'],
    },
    {
      schemaVersion: 1,
      id: 'inventory-reorder-v1',
      version: '1.0.0',
      title: 'Inventory Reorder',
      summary: 'Detect low-stock products and generate reorder recommendations.',
      category: 'ops',
      difficulty: 'DIFFICULTY_EASY',
      estimatedRows: 200,
      parameters: [
        { name: 'task', label: 'Task', type: 'PARAMETER_TYPE_TEXTAREA', required: true, defaultValue: 'Identify products below reorder threshold and generate purchase orders.', placeholder: 'Describe what the agent should do...' },
        { name: 'planning_horizon_days', label: 'Planning horizon', type: 'PARAMETER_TYPE_NUMBER', defaultValue: 14, min: 1, max: 90 },
        { name: 'warehouse', label: 'Warehouse', type: 'PARAMETER_TYPE_SELECT', defaultValue: 'all', options: [{ value: 'all', label: 'All' }, { value: 'east', label: 'East' }, { value: 'west', label: 'West' }] },
      ],
      outputTables: ['stockout_risks', 'purchase_orders', 'purchase_order_lines'],
      tags: ['ops', 'inventory', 'supply-chain'],
    },
  ],
};

const rawPreview = {
  schemaVersion: 1,
  presetId: 'invoice-audit-v1',
  presetVersion: '1.0.0',
  valid: true,
  warnings: [],
  renderedPrompt: 'You are working with /data/input.db which contains tables: customers (25 rows), invoices (120 rows), notes (80 rows).\n\nYour task: Find overdue invoices above $500 and draft next actions for account managers.\n\nWrite your findings to /data/output.db in these tables: findings, recommended_actions, email_drafts, agent_notes.',
  inputSummary: { tables: [{ name: 'customers', rows: 25 }, { name: 'invoices', rows: 120 }, { name: 'notes', rows: 80 }] },
  outputSummary: { tables: [{ name: 'findings' }, { name: 'recommended_actions' }, { name: 'email_drafts' }, { name: 'agent_notes' }] },
};

const rawPreviewWithWarnings = {
  ...rawPreview,
  warnings: ['Input DB has only 3 invoices matching the minimum amount filter.'],
  renderedPrompt: 'You are working with /data/input.db which contains tables: customers (25 rows), invoices (3 rows).\n\nYour task: Find overdue invoices above $500 and draft next actions.',
  inputSummary: { tables: [{ name: 'customers', rows: 25 }, { name: 'invoices', rows: 3 }] },
};

const rawPreviewInvalid = {
  schemaVersion: 1,
  presetId: 'invoice-audit-v1',
  presetVersion: '1.0.0',
  valid: false,
  warnings: ['Task is required.'],
  fieldErrors: [{ field: 'task', code: 'required', message: 'Task is required.' }],
  renderedPrompt: '',
  inputSummary: { tables: [] },
  outputSummary: { tables: [] },
};

const rawStartResponse = {
  schemaVersion: 1,
  sessionId: 'run_20260513_invoice_audit',
  runId: 'run_20260513_invoice_audit',
  accepted: true,
  status: 'starting',
  preset: {
    schemaVersion: 1,
    id: 'invoice-audit-v1',
    version: '1.0.0',
    inputDbPath: '.claw-runs/preset-runs/run_20260513_invoice_audit/input.db',
    outputDbPath: '.claw-runs/preset-runs/run_20260513_invoice_audit/output.db',
  },
};

const presetList = fromJson(PresetListResponseSchema, rawPresetList as any);

export const presetFixtures = {
  presets: presetList.presets,
  presetList,
  presetListJson: rawPresetList,
  preview: fromJson(PreviewResultSchema, rawPreview as any),
  previewJson: rawPreview,
  previewWithWarnings: fromJson(PreviewResultSchema, rawPreviewWithWarnings as any),
  previewWithWarningsJson: rawPreviewWithWarnings,
  previewInvalid: fromJson(PreviewResultSchema, rawPreviewInvalid as any),
  previewInvalidJson: rawPreviewInvalid,
  startResponse: fromJson(StartPresetRunResponseSchema, rawStartResponse as any),
  startResponseJson: rawStartResponse,
  toJson,
};
