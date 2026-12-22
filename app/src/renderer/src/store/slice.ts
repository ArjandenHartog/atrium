import type { StoreApi } from 'zustand'
import type { AppState } from './types'

export type Set = StoreApi<AppState>['setState']
export type Get = StoreApi<AppState>['getState']
