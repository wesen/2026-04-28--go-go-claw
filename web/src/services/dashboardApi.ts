import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import { fromJson } from '@bufbuild/protobuf';
import {
  PresetDetailResponseSchema,
  PresetListResponseSchema,
  PreviewResultSchema,
  StartPresetRunResponseSchema,
} from '@/pb/proto/claw/presets/v1/presets_pb';
import type {
  DashboardSnapshotResponse,
  DashboardSessionResponse,
  StartRunRequest,
  PresetDetailResponse,
  PresetListResponse,
  PreviewResult,
  StartPresetRunResponse,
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

    getPresets: build.query<PresetListResponse, void>({
      query: () => '/presets',
      transformResponse: (response: unknown) => fromJson(PresetListResponseSchema, response as any),
      providesTags: ['Preset'],
    }),

    getPreset: build.query<PresetDetailResponse, string>({
      query: (presetId) => `/presets/${presetId}`,
      transformResponse: (response: unknown) => fromJson(PresetDetailResponseSchema, response as any),
      providesTags: (_r, _e, presetId) => [{ type: 'Preset', id: presetId }],
    }),

    previewPreset: build.mutation<PreviewResult, { presetId: string; body: Record<string, unknown> }>({
      query: ({ presetId, body }) => ({ url: `/presets/${presetId}/preview`, method: 'POST', body }),
      transformResponse: (response: unknown) => fromJson(PreviewResultSchema, response as any),
    }),

    startPresetRun: build.mutation<StartPresetRunResponse, { presetId: string; body: Record<string, unknown> }>({
      query: ({ presetId, body }) => ({ url: `/presets/${presetId}/start`, method: 'POST', body }),
      transformResponse: (response: unknown) => fromJson(StartPresetRunResponseSchema, response as any),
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
