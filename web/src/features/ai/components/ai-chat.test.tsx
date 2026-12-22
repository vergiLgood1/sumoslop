import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { ApiError } from '@/lib/api-error';

import type { AIModel, Attachment, ChatInput, ChatResult } from '../api/types';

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

function attachment(overrides: Partial<Attachment> = {}): Attachment {
  return {
    id: 'att-1',
    filename: 'catatan.txt',
    mime_type: 'text/plain',
    kind: 'text',
    size_bytes: 9,
    expires_at: '2026-12-22T10:15:00Z',
    ...overrides
  };
}

function renderChat(
  onSend = vi.fn<(input: ChatInput) => Promise<ChatResult>>(),
  overrides: {
    onUploadAttachment?: (file: File) => Promise<Attachment>;
    onDeleteAttachment?: (id: string) => Promise<void>;
  } = {}
) {
  const onUploadAttachment =
    overrides.onUploadAttachment ?? vi.fn(async (_file: File) => attachment());
  const onDeleteAttachment =
    overrides.onDeleteAttachment ?? vi.fn(async (_id: string) => {});
  render(
    <AIChat
      models={models}
      onDeleteAttachment={onDeleteAttachment}
      onSend={onSend}
      onUploadAttachment={onUploadAttachment}
    />
  );
  return { onSend, onUploadAttachment, onDeleteAttachment };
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

  it('keeps the model and mode pickers in the composer toolbar', async () => {
    const user = userEvent.setup();
    const { onSend } = renderChat(
      vi.fn<(input: ChatInput) => Promise<ChatResult>>().mockResolvedValue(result())
    );

    const modelButton = screen.getByRole('button', { name: 'Pilih model' });
    expect(modelButton.closest('header')).toBeNull();
    expect(modelButton.closest('form')).not.toBeNull();
    expect(screen.getByRole('button', { name: 'Mode AI' })).toHaveTextContent('Auto');

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(onSend).toHaveBeenNthCalledWith(1, {
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }]
    });

    await user.click(screen.getByRole('button', { name: 'Mode AI' }));
    await user.click(await screen.findByRole('menuitem', { name: 'High' }));
    expect(screen.getByRole('button', { name: 'Mode AI' })).toHaveTextContent('High');
    await user.type(screen.getByLabelText('Pesan'), 'lagi');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    await waitFor(() => expect(onSend).toHaveBeenCalledTimes(2));
    expect(onSend).toHaveBeenNthCalledWith(2, {
      model: 'gpt-4o-mini',
      messages: [
        { role: 'user', content: 'halo' },
        { role: 'assistant', content: 'halo juga' },
        { role: 'user', content: 'lagi' }
      ],
      reasoning_effort: 'high'
    });
  });

  it('uploads files, disables send while pending, sends ids, and deletes on remove', async () => {
    const user = userEvent.setup();
    let resolveUpload!: (value: Attachment) => void;
    const onUploadAttachment = vi.fn<(file: File) => Promise<Attachment>>(
      () =>
        new Promise<Attachment>((resolve) => {
          resolveUpload = resolve;
        })
    );
    const onDeleteAttachment = vi.fn(async (_id: string) => {});
    const onSend = vi
      .fn<(input: ChatInput) => Promise<ChatResult>>()
      .mockResolvedValue(result());
    renderChat(onSend, { onUploadAttachment, onDeleteAttachment });

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File(['halo file'], 'catatan.txt', { type: 'text/plain' })
    );

    expect(screen.getByText('catatan.txt')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Kirim' })).toBeDisabled();
    expect(onUploadAttachment).toHaveBeenCalledTimes(1);
    expect(onUploadAttachment.mock.calls[0][0].name).toBe('catatan.txt');

    await act(async () => {
      resolveUpload(attachment());
    });
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled()
    );

    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(onSend).toHaveBeenCalledWith({
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }],
      attachments: ['att-1']
    });
    expect(screen.queryByRole('button', { name: 'Hapus lampiran catatan.txt' })).toBeNull();

    onUploadAttachment.mockResolvedValueOnce(
      attachment({ id: 'att-2', filename: 'lain.txt', size_bytes: 4 })
    );
    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File(['lagi'], 'lain.txt', { type: 'text/plain' })
    );
    await user.click(
      await screen.findByRole('button', { name: 'Hapus lampiran lain.txt' })
    );
    expect(onDeleteAttachment).toHaveBeenCalledWith('att-2');
    expect(screen.queryByText('lain.txt')).not.toBeInTheDocument();
  });

  it('disables send on upload error and keeps the chip until removed without deleting', async () => {
    const user = userEvent.setup();
    const onDeleteAttachment = vi.fn(async (_id: string) => {});
    renderChat(vi.fn().mockResolvedValue(result()), {
      onUploadAttachment: vi.fn().mockRejectedValue(
        new ApiError('data tidak valid', 422, {
          file: 'PDF tidak memiliki teks yang dapat dibaca'
        })
      ),
      onDeleteAttachment
    });

    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File(['%PDF'], 'scan.pdf', { type: 'application/pdf' })
    );

    expect(
      await screen.findByText('PDF tidak memiliki teks yang dapat dibaca')
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Kirim' })).toBeDisabled();
    await user.click(screen.getByRole('button', { name: 'Hapus lampiran scan.pdf' }));
    expect(onDeleteAttachment).not.toHaveBeenCalled();
    expect(screen.queryByText('scan.pdf')).not.toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled()
    );
  });

  it('allows sending an attachment-only message', async () => {
    const user = userEvent.setup();
    const onSend = vi
      .fn<(input: ChatInput) => Promise<ChatResult>>()
      .mockResolvedValue(result());
    renderChat(onSend, {
      onUploadAttachment: vi.fn(async (_file: File) => attachment())
    });

    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File(['halo file'], 'catatan.txt', { type: 'text/plain' })
    );
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled()
    );
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(onSend).toHaveBeenCalledWith({
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: '' }],
      attachments: ['att-1']
    });
  });

  it('rejects image uploads when the selected model has no vision', async () => {
    const user = userEvent.setup();
    const onUploadAttachment = vi.fn(async (_file: File) =>
      attachment({
        id: 'img-1',
        filename: 'foto.png',
        mime_type: 'image/png',
        kind: 'image',
        size_bytes: 4
      })
    );
    renderChat(vi.fn().mockResolvedValue(result()), { onUploadAttachment });

    await user.click(screen.getByRole('button', { name: 'Pilih model' }));
    await user.click(
      await screen.findByRole('menuitem', { name: /Qwen 3.7 Flash/ })
    );
    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'foto.png', {
        type: 'image/png'
      })
    );

    expect(await screen.findByText('Model ini tidak mendukung gambar.')).toBeInTheDocument();
    expect(onUploadAttachment).not.toHaveBeenCalled();
    expect(screen.queryByText('foto.png')).not.toBeInTheDocument();
  });

  it('warns and disables send after switching to a non-vision model with an image chip', async () => {
    const user = userEvent.setup();
    renderChat(vi.fn().mockResolvedValue(result()), {
      onUploadAttachment: vi.fn(async (_file: File) =>
        attachment({
          id: 'img-1',
          filename: 'foto.png',
          mime_type: 'image/png',
          kind: 'image',
          size_bytes: 4
        })
      )
    });

    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'foto.png', {
        type: 'image/png'
      })
    );
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled()
    );
    await user.type(screen.getByLabelText('Pesan'), 'lihat');
    await user.click(screen.getByRole('button', { name: 'Pilih model' }));
    await user.click(
      await screen.findByRole('menuitem', { name: /Qwen 3.7 Flash/ })
    );

    expect(await screen.findByText('Model ini tidak mendukung gambar.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Kirim' })).toBeDisabled();
    expect(screen.getByText('foto.png')).toBeInTheDocument();
  });

  it('shows turn attachment metadata and reuses ids for regenerate and edit', async () => {
    const user = userEvent.setup();
    const onSend = vi
      .fn<(input: ChatInput) => Promise<ChatResult>>()
      .mockResolvedValueOnce(result({ content: 'jawaban satu' }))
      .mockResolvedValueOnce(result({ id: 'chatcmpl-2', content: 'jawaban ulang' }))
      .mockResolvedValueOnce(result({ id: 'chatcmpl-3', content: 'jawaban edit' }));
    renderChat(onSend, {
      onUploadAttachment: vi.fn(async (_file: File) => attachment())
    });

    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File(['halo file'], 'catatan.txt', { type: 'text/plain' })
    );
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled()
    );
    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    expect(await screen.findByText('jawaban satu')).toBeInTheDocument();
    expect(screen.getByText('catatan.txt')).toBeInTheDocument();
    expect(onSend).toHaveBeenNthCalledWith(1, {
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }],
      attachments: ['att-1']
    });

    await user.click(screen.getByRole('button', { name: 'Regenerasi jawaban' }));
    expect(await screen.findByText('jawaban ulang')).toBeInTheDocument();
    expect(onSend).toHaveBeenNthCalledWith(2, {
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }],
      attachments: ['att-1']
    });

    await user.click(screen.getByRole('button', { name: 'Edit pesan' }));
    expect(screen.getByLabelText('Pesan')).toHaveValue('halo');
    expect(
      screen.getByRole('button', { name: 'Hapus lampiran catatan.txt' })
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    expect(await screen.findByText('jawaban edit')).toBeInTheDocument();
    expect(onSend).toHaveBeenNthCalledWith(3, {
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }],
      attachments: ['att-1']
    });
  });

  it('revokes preview object URLs when removing or clearing chips with new chat', async () => {
    const user = userEvent.setup();
    const createObjectURL = vi
      .fn()
      .mockReturnValueOnce('blob:preview-1')
      .mockReturnValueOnce('blob:preview-2');
    const revokeObjectURL = vi.fn();
    const OriginalURL = URL;
    class MockURL extends OriginalURL {
      static createObjectURL = createObjectURL;
      static revokeObjectURL = revokeObjectURL;
    }
    vi.stubGlobal('URL', MockURL);

    const image = attachment({
      id: 'img-1',
      filename: 'foto.png',
      mime_type: 'image/png',
      kind: 'image',
      size_bytes: 4
    });
    renderChat(vi.fn().mockResolvedValue(result()), {
      onUploadAttachment: vi.fn(async (_file: File) => image)
    });

    const input = screen.getByLabelText('Pilih file lampiran');
    const file = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'foto.png', {
      type: 'image/png'
    });
    await user.upload(input, file);
    await user.click(
      await screen.findByRole('button', { name: 'Hapus lampiran foto.png' })
    );
    expect(createObjectURL).toHaveBeenCalledTimes(1);
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:preview-1');

    await user.upload(input, file);
    await screen.findByRole('button', { name: 'Hapus lampiran foto.png' });
    await user.click(screen.getByRole('button', { name: 'Percakapan baru' }));
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:preview-2');
    expect(screen.queryByRole('button', { name: 'Hapus lampiran foto.png' })).toBeNull();
  });
});
