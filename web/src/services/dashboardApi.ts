import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import type { DashboardSnapshotResponse, DashboardSessionResponse, StartRunRequest } from '@/types';

export const dashboardApi = createApi({
  reducerPath: 'dashboardApi',
  baseQuery: fetchBaseQuery({ baseUrl: '/api/dashboard' }),
  tagTypes: ['Session', 'Run'],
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
  }),
});

export const { useGetSnapshotQuery, useStartSessionMutation, useStopSessionMutation, useAbortSessionMutation } = dashboardApi;
