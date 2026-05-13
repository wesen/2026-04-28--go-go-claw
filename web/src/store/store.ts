import { configureStore } from '@reduxjs/toolkit';
import { dashboardSlice } from './dashboardSlice';
import { dashboardApi } from '../services/dashboardApi';

export const store = configureStore({
  reducer: {
    dashboard: dashboardSlice.reducer,
    [dashboardApi.reducerPath]: dashboardApi.reducer,
  },
  middleware: (getDefaultMiddleware) =>
    getDefaultMiddleware().concat(dashboardApi.middleware),
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
