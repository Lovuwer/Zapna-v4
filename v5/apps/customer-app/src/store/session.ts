import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { HomeFeedEnvelope } from '../api/envelope';
import type { Session } from '../api/session';
import { persistStorage } from './persist';

function createCacheIdentity(): string {
  return `session:${Date.now().toString(36)}:${Math.random().toString(36).slice(2)}`;
}

export interface SessionStore {
  /** Opaque, non-PII partition for server-authoritative shopping caches. */
  cacheIdentity: string;
  lastSession: Session | null;
  /** Which location `lastSession` was resolved for; a session is not portable between them. */
  lastSessionKey: string | null;
  lastFeeds: Record<string, HomeFeedEnvelope>;
  setLastSession(session: Session, key: string): void;
  setLastFeed(tabId: string, feed: HomeFeedEnvelope): void;
  /** Ends the cache lifetime so a later login at the same location cannot see this session. */
  rotateCacheIdentity(): void;
}

export const useSession = create<SessionStore>()(
  persist(
    (set) => ({
      cacheIdentity: createCacheIdentity(),
      lastSession: null,
      lastSessionKey: null,
      lastFeeds: {},
      setLastSession: (lastSession, lastSessionKey) => set({ lastSession, lastSessionKey }),
      setLastFeed: (tabId, feed) => set((state) => ({ lastFeeds: { ...state.lastFeeds, [tabId]: feed } })),
      rotateCacheIdentity: () =>
        set({
          cacheIdentity: createCacheIdentity(),
          lastSession: null,
          lastSessionKey: null,
          lastFeeds: {},
        }),
    }),
    { name: 'zapna-session', storage: persistStorage }
  )
);
