import '@testing-library/jest-dom/vitest';
import { configure } from '@testing-library/react';
import { vi } from 'vitest';

// Routes are lazy chunks; under a full parallel run a chunk can take over the default
// 1s before it renders.
configure({ asyncUtilTimeout: 5000 });

// jsdom ships no matchMedia; several UI primitives read it on mount.
if (!window.matchMedia) {
  window.matchMedia = vi.fn().mockImplementation((query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
    dispatchEvent: vi.fn()
  }));
}

// Node >= 24 defines a global localStorage that stays undefined without
// --localstorage-file, shadowing jsdom's. UI code that remembers preferences needs one.
if (!globalThis.localStorage) {
  const store = new Map<string, string>();
  const shim: Storage = {
    get length() {
      return store.size;
    },
    key: (index) => [...store.keys()][index] ?? null,
    getItem: (key) => store.get(key) ?? null,
    setItem: (key, value) => void store.set(key, String(value)),
    removeItem: (key) => void store.delete(key),
    clear: () => store.clear()
  };
  Object.defineProperty(globalThis, 'localStorage', { value: shim, configurable: true });
}

// Base UI measures anchors and popups on open.
if (!globalThis.ResizeObserver) {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
}

if (!Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = vi.fn();
}

// jsdom ships its own AbortSignal, and Node's undici Request refuses it. React Router
// builds a client Request on every navigation, so the signal is dropped in tests. The
// app never depends on request abort semantics; this only affects the test runtime.
const NativeRequest = globalThis.Request;
if (NativeRequest) {
  globalThis.Request = class Request extends NativeRequest {
    constructor(input: RequestInfo | URL, init?: RequestInit) {
      if (init?.signal) {
        const { signal: _signal, ...rest } = init;
        super(input, rest);
      } else {
        super(input, init);
      }
    }
  } as typeof Request;
}
