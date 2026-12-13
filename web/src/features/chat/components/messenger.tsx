import { SubmitEvent, useCallback, useEffect, useRef, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import { useChatStore } from '../utils/store';
import type { Attachment, Message } from '../utils/types';
import { ConversationList } from './conversation-list';
import { ConversationSelect } from './conversation-select';
import { ChatArea } from './chat-area';

export function Messenger() {
  const {
    conversations,
    selectedConversationId,
    draft,
    selectConversation,
    setDraft,
    sendMessage,
    addIncomingMessage,
    advanceReplyCursor,
    getActiveConversation
  } = useChatStore();

  const [attachments, setAttachments] = useState<Attachment[]>([]);
  // Clear attachments when switching conversations (adjusting state during render, per React docs)
  const [attachmentsConversationId, setAttachmentsConversationId] =
    useState(selectedConversationId);
  if (attachmentsConversationId !== selectedConversationId) {
    setAttachmentsConversationId(selectedConversationId);
    setAttachments([]);
  }
  const shouldReduceMotion = useReducedMotion();
  const replyTimeoutsRef = useRef<Set<number>>(new Set());
  const selectedRef = useRef(selectedConversationId);

  useEffect(() => {
    selectedRef.current = selectedConversationId;
  }, [selectedConversationId]);

  useEffect(() => {
    const timeouts = replyTimeoutsRef.current;
    return () => {
      timeouts.forEach((id) => window.clearTimeout(id));
      timeouts.clear();
    };
  }, []);

  const handleAddAttachments = useCallback((files: FileList) => {
    const newAttachments: Attachment[] = Array.from(files).map((file) => ({
      id: 'file-' + Date.now() + '-' + Math.random().toString(36).slice(2, 7),
      name: file.name,
      size: file.size,
      type: file.type
    }));
    setAttachments((prev) => [...prev, ...newAttachments]);
  }, []);

  const handleRemoveAttachment = useCallback((id: string) => {
    setAttachments((prev) => prev.filter((a) => a.id !== id));
  }, []);

  const handleSubmit = useCallback(
    (e: SubmitEvent<HTMLFormElement>) => {
      e.preventDefault();
      const active = getActiveConversation();
      if ((!draft.trim() && attachments.length === 0) || !active) return;

      const conversationId = active.id;
      sendMessage(draft, attachments.length > 0 ? attachments : undefined);
      setAttachments([]);

      const autoReplies = active.autoReplies;
      if (!autoReplies.length) return;

      const delay = shouldReduceMotion ? 0 : 900;
      const timeoutId = window.setTimeout(() => {
        replyTimeoutsRef.current.delete(timeoutId);

        // Read the cursor when the reply fires, so two quick sends queue two different
        // replies instead of both closing over the same one.
        const cursor = useChatStore.getState().replyCursor[conversationId] ?? 0;
        const reply = autoReplies[cursor % autoReplies.length];
        const timestamp = new Date().toLocaleTimeString('en-US', {
          hour: '2-digit',
          minute: '2-digit'
        });
        const incoming: Message = {
          id: 'incoming-' + crypto.randomUUID(),
          sender: 'contact',
          author: active.name,
          text: reply,
          timestamp
        };

        addIncomingMessage(conversationId, incoming);
        advanceReplyCursor(conversationId);
      }, delay);
      replyTimeoutsRef.current.add(timeoutId);
    },
    [
      draft,
      attachments,
      shouldReduceMotion,
      getActiveConversation,
      sendMessage,
      addIncomingMessage,
      advanceReplyCursor
    ]
  );

  const activeConversation = getActiveConversation();
  if (!activeConversation) return null;

  return (
    <div className='border-border/50 bg-background/70 relative grid min-h-0 w-full grid-rows-[auto,1fr] gap-3 overflow-hidden rounded-2xl border p-3 backdrop-blur-xl sm:gap-4 sm:p-4 lg:[grid-template-columns:30%_1fr] lg:grid-rows-[1fr] lg:gap-4 lg:rounded-3xl lg:p-5'>
      <ConversationSelect
        conversations={conversations}
        selectedId={selectedConversationId}
        onSelect={selectConversation}
      />
      <ConversationList
        conversations={conversations}
        selectedId={selectedConversationId}
        onSelect={selectConversation}
      />
      <ChatArea
        conversation={activeConversation}
        draft={draft}
        onDraftChange={setDraft}
        onSubmit={handleSubmit}
        attachments={attachments}
        onAddAttachments={handleAddAttachments}
        onRemoveAttachment={handleRemoveAttachment}
      />
    </div>
  );
}
