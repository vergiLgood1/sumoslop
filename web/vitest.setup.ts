import '@testing-library/jest-dom/vitest';
import { vi } from 'vitest';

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
