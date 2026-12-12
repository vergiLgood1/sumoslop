export type DemoTextPart = {
  type: 'text';
  text: string;
};

export type DemoReasoningPart = {
  type: 'reasoning';
  text: string;
};

export type DemoToolPart = {
  type: 'tool';
  toolName: string;
  input: unknown;
  output?: unknown;
};

export type DemoPart = DemoTextPart | DemoReasoningPart | DemoToolPart;

/** The message shape for this demo (scripted tools, no data parts). */
export type DemoUIMessage = {
  id: string;
  role: 'user' | 'assistant';
  parts: DemoPart[];
};

export type DemoTurn = {
  user: string;
  reasoning: string;
  tool?: {
    name: string;
    input: unknown;
    output: unknown;
  };
  text: string;
};

/**
 * A scripted AI conversation. It streams through local timers — no model, API
 * route, network request, or API key. The script shows off reasoning, a tool
 * call, and streamed text across two turns.
 */
export const demoTurns: DemoTurn[] = [
  {
    user: 'How did revenue do last month, and what should I focus on next?',
    reasoning:
      "The user is asking two things — last month's revenue trend and a recommendation. I'll pull the numbers from the metrics tool first, then base the suggestion on what the data shows.",
    tool: {
      name: 'getRevenue',
      input: { period: 'last-month' },
      output: {
        period: 'last-month',
        revenue: 1250,
        changePct: 12.5,
        topDriver: 'returning customers'
      }
    },
    text:
      'Last month you brought in $1,250 — up 12.5% from the month before, so revenue is clearly trending up. Most of that growth came from returning customers.'
  },
  {
    user: 'Great. Where should I put my energy next?',
    reasoning:
      "Revenue is healthy and driven by retention, so the weak spot is acquisition. I'll point them there with a concrete, low-lift action.",
    text:
      "Since returning customers are carrying growth, I'd shift focus to new-customer acquisition — it slipped about 20% this period. A referral incentive or a small targeted campaign would rebalance the funnel without much lift."
  }
];

/** Empty initial transcript — the demo streams as the user presses Send. */
export const initialMessages: DemoUIMessage[] = [];

/** Split scripted text into small chunks so it streams word by word. */
export function chunkText(text: string, wordsPerChunk = 3): string[] {
  const words = text.split(' ');
  const chunks: string[] = [];
  for (let i = 0; i < words.length; i += wordsPerChunk) {
    const chunk = words.slice(i, i + wordsPerChunk).join(' ');
    chunks.push(i + wordsPerChunk >= words.length ? chunk : chunk + ' ');
  }
  return chunks;
}