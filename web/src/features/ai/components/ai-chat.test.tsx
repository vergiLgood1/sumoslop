import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { ApiError } from '@/lib/api-error';

import type { AIModel, ChatInput, ChatResult } from '../api/types';

import { AIChat } from './ai-chat';

const models: AIModel[] = [
  {
    id: 'gpt-4o-mini',
    display_name: 'GPT-4o mini',
    description: 'cepat',
    context_window: 128000,
    max_output_tokens: 16384,
    input_price_per_1m: 2000,
    output_price_per_1m: 8000,
    currency: 'IDR',
    supports_vision: true,
    is_active: true
  },
  {
    id: 'qwen3.7-flash',
    display_name: 'Qwen 3.7 Flash',
    description: 'hemat',
    context_window: 64000,
    max_output_tokens: 8192,
    input_price_per_1m: 800,
    output_price_per_1m: 3200,
    currency: 'IDR',
    supports_vision: false,
    is_active: true
  }
];

function result(overrides: Partial<ChatResult> = {}): ChatResult {
  return {
    id: 'chatcmpl-1',
    created: '2026-12-18T00:00:00.000Z',
    model: 'gpt-4o-mini',
    content: 'halo juga',
    finish_reason: 'stop',
    prompt_tokens: 100,
    completion_tokens: 50,
    total_tokens: 150,
    cost: 200,
    ...overrides
  };
}

function renderChat(onSend = vi.fn<(input: ChatInput) => Promise<ChatResult>>()) {
  render(<AIChat models={models} onSend={onSend} />);
  return { onSend };
}

describe('AIChat', () => {
  it('sends the full conversation history in order', async () => {
    const user = userEvent.setup();
    const onSend = vi
      .fn<(input: ChatInput) => Promise<ChatResult>>()
      .mockResolvedValueOnce(result())
      .mockResolvedValueOnce(result({ id: 'chatcmpl-2', content: 'lanjut juga' }));
    renderChat(onSend);

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(onSend).toHaveBeenNthCalledWith(1, {
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }]
    });
    expect(screen.getByLabelText('Pesan')).toHaveValue('');

    await user.type(screen.getByLabelText('Pesan'), 'lanjut');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByText('lanjut juga')).toBeInTheDocument();
    expect(onSend).toHaveBeenNthCalledWith(2, {
      model: 'gpt-4o-mini',
      messages: [
        { role: 'user', content: 'halo' },
        { role: 'assistant', content: 'halo juga' },
        { role: 'user', content: 'lanjut' }
      ]
    });
  });

  it('sends with the selected model and shows its pricing', async () => {
    const user = userEvent.setup();
    const onSend = vi.fn().mockResolvedValue(result());
    renderChat(onSend);

    await user.click(screen.getByRole('button', { name: 'Pilih model' }));
    expect(await screen.findByText('Qwen 3.7 Flash')).toBeInTheDocument();
    expect(screen.getByText(/Rp\s?800\/1M input/)).toBeInTheDocument();
    await user.click(screen.getByRole('menuitem', { name: /Qwen 3.7 Flash/ }));

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(onSend).toHaveBeenCalledWith({
      model: 'qwen3.7-flash',
      messages: [{ role: 'user', content: 'halo' }]
    });
  });

  it('renders the assistant reply with token and cost metadata', async () => {
    const user = userEvent.setup();
    renderChat(vi.fn().mockResolvedValue(result()));

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(screen.getByText(/Rp\s?200/)).toBeInTheDocument();
    expect(screen.getByText(/150 token/)).toBeInTheDocument();
  });

  it('disables send while a request is pending', async () => {
    const user = userEvent.setup();
    let resolve!: (value: ChatResult) => void;
    const pending = new Promise<ChatResult>((done) => {
      resolve = done;
    });
    renderChat(vi.fn(() => pending));

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    const send = screen.getByRole('button', { name: 'Kirim' });
    await user.click(send);

    expect(send).toBeDisabled();

    await act(async () => {
      resolve(result());
      await pending;
    });
    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(send).toBeDisabled();
    expect(screen.getByLabelText('Pesan')).toBeEnabled();
  });

  it('starts a new conversation and keeps the previous one in history', async () => {
    const user = userEvent.setup();
    renderChat(vi.fn().mockResolvedValue(result()));

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    expect(await screen.findByText('halo juga')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Percakapan baru' }));

    expect(screen.queryByText('halo juga')).not.toBeInTheDocument();
    expect(screen.queryByLabelText('Pesan Anda')).not.toBeInTheDocument();
    expect(screen.getByText('Mau mulai dari mana?')).toBeInTheDocument();
    expect(screen.getByLabelText('Pesan')).toHaveValue('');

    const historyItem = screen.getByRole('button', { name: 'halo' });
    await user.click(historyItem);
    expect(await screen.findByText('halo juga')).toBeInTheDocument();
  });

  it('shows an insufficient balance error and restores the unsent text', async () => {
    const user = userEvent.setup();
    renderChat(
      vi.fn().mockRejectedValueOnce(new ApiError('saldo tidak mencukupi', 402))
    );

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('saldo tidak mencukupi');
    expect(screen.getByLabelText('Pesan')).toHaveValue('halo');
    expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled();
  });

  it('shows a validation/upstream error message', async () => {
    const user = userEvent.setup();
    renderChat(
      vi
        .fn()
        .mockRejectedValueOnce(new ApiError('prompt melebihi batas context model', 422))
    );

    await user.type(screen.getByLabelText('Pesan'), 'panjang');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'prompt melebihi batas context model'
    );
  });
});
