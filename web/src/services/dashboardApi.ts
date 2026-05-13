import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import type {
  DashboardSnapshotResponse,
  DashboardSessionResponse,
  StartRunRequest,
  ListPresetsResponse,
  PresetSummary,
  PresetPreviewRequest,
  PresetPreviewResponse,
  PresetStartRequest,
  PresetStartResponse,
} from '@/types';

export const dashboardApi = createApi({
  reducerPath: 'dashboardApi',
  baseQuery: fetchBaseQuery({ baseUrl: '/api/dashboard' }),
  tagTypes: ['Session', 'Run', 'Preset'],
  endpoints: (build) => ({
    getSnapshot: build.query<DashboardSnapshotResponse, string>({
      query: (sessionId) => `/sessions/${sessionId}`,
      providesTags: (_r, _e, sessionId) => [{ type: 'Session', id: sessionId }],
    }),
    startSession: build.mutation<DashboardSessionResponse, StartRunRequest>({
      query: (body) => ({ url: '/sessions', method: 'POST', body }),
      invalidatesTags: ['Run'],
    }),
    stopSession: build.mutation<{ error?: string }, string>({
      query: (sessionId) => ({ url: `/sessions/${sessionId}/stop`, method: 'POST' }),
    }),
    abortSession: build.mutation<{ error?: string }, string>({
      query: (sessionId) => ({ url: `/sessions/${sessionId}/abort`, method: 'POST' }),
    }),

    // ─── Preset endpoints ─────────────────────────────────────────────

    getPresets: build.query<ListPresetsResponse, void>({
      query: () => '/presets',
      providesTags: ['Preset'],
    }),

    getPreset: build.query<PresetSummary, string>({
      query: (presetId) => `/presets/${presetId}`,
      providesTags: (_r, _e, presetId) => [{ type: 'Preset', id: presetId }],
    }),

    previewPreset: build.mutation<PresetPreviewResponse, { presetId: string; body: PresetPreviewRequest }>({
      query: ({ presetId, body }) => ({ url: `/presets/${presetId}/preview`, method: 'POST', body }),
    }),

    startPresetRun: build.mutation<PresetStartResponse, { presetId: string; body: PresetStartRequest }>({
      query: ({ presetId, body }) => ({ url: `/presets/${presetId}/start`, method: 'POST', body }),
      invalidatesTags: ['Run'],
    }),
  }),
});

export const {
  useGetSnapshotQuery,
  useStartSessionMutation,
  useStopSessionMutation,
  useAbortSessionMutation,
  useGetPresetsQuery,
  useGetPresetQuery,
  usePreviewPresetMutation,
  useStartPresetRunMutation,
} = dashboardApi;
