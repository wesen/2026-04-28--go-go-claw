import type { Meta, StoryObj } from '@storybook/react';
import { DashboardShell } from './DashboardShell';
import { fixtures } from '../../../services/msw/fixtures';
import { presetFixtures } from '../../../services/msw/presetFixtures';
import type { TimelineEntity, PresetPreviewResponse } from '@/types';

const meta = {
  title: 'Organisms/DashboardShell',
  component: DashboardShell,
  tags: ['autodocs'],
} satisfies Meta<typeof DashboardShell>;

export default meta;
type Story = StoryObj<typeof meta>;

const timelineEntities: TimelineEntity[] = [
  { kind: 'ClawThinking', id: 'think-1', tombstone: false, payload: fixtures.thinking as any },
  { kind: 'ClawMessage', id: 'msg-1', tombstone: false, payload: fixtures.message as any },
  { kind: 'ClawToolExecution', id: 'tc-1', tombstone: false, payload: fixtures.toolExecution as any },
  { kind: 'ClawBashExecution', id: 'bash-1', tombstone: false, payload: fixtures.bashExecution as any },
];

export const WithSelectedRun: Story = {
  args: {
    runs: fixtures.runs,
    selectedRunId: 'run-1',
    selectedRun: fixtures.runs[0],
    timelineEntities,
    wsStatus: 'hydrated',
    showRawFrames: false,
    onSelectRun: () => {},
    onStartRun: () => {},
    presets: presetFixtures.presets,
    onPreviewPreset: async () => null,
    onStartPresetRun: async () => {},
    onToggleRawFrames: () => {},
  },
};

export const Empty: Story = {
  args: {
    runs: [],
    selectedRunId: null,
    selectedRun: null,
    timelineEntities: [],
    wsStatus: 'connected',
    showRawFrames: false,
    onSelectRun: () => {},
    onStartRun: () => {},
    presets: presetFixtures.presets,
    onPreviewPreset: async () => null,
    onStartPresetRun: async () => {},
    onToggleRawFrames: () => {},
  },
};

export const Disconnected: Story = {
  args: {
    runs: fixtures.runs,
    selectedRunId: null,
    selectedRun: null,
    timelineEntities: [],
    wsStatus: 'disconnected',
    showRawFrames: false,
    onSelectRun: () => {},
    onStartRun: () => {},
    presets: [],
    presetsLoading: true,
    onPreviewPreset: async () => null,
    onStartPresetRun: async () => {},
    onToggleRawFrames: () => {},
  },
};

export const WithScenarioLauncher: Story = {
  args: {
    runs: fixtures.runs,
    selectedRunId: null,
    selectedRun: null,
    timelineEntities: [],
    wsStatus: 'hydrated',
    showRawFrames: false,
    onSelectRun: () => {},
    onStartRun: () => {},
    presets: presetFixtures.presets,
    onPreviewPreset: async (presetId, parameters) => {
      console.log('preview', presetId, parameters);
      await new Promise((r) => setTimeout(r, 300));
      return presetFixtures.preview as PresetPreviewResponse;
    },
    onStartPresetRun: async (presetId, parameters) => {
      console.log('start', presetId, parameters);
      await new Promise((r) => setTimeout(r, 500));
    },
    onToggleRawFrames: () => {},
  },
};
