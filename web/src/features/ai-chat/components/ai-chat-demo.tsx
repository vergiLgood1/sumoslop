import { useEffect, useRef, useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { LoadingButton } from '@/components/ui/loading-button';
import { Icons } from '@/components/icons';
import { cn } from '@/lib/utils';
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport
} from '@/components/ui/message-scroller';
import { Message, MessageAvatar, MessageContent } from '@/components/ui/message';
import { Bubble, BubbleContent } from '@/components/ui/bubble';
import { Marker, MarkerContent, MarkerIcon } from '@/components/ui/marker';
import {
  chunkText,
  demoTurns,
  initialMessages,
  type DemoToolPart,
  type DemoTurn,
  type DemoUIMessage
} from '../chat';

type DemoStatus = 'ready' | 'submitted' | 'streaming';

type Step = {
  delay: number;
  apply: (messages: DemoUIMessage[]) => DemoUIMessage[];
};

function appendPart(
  messages: DemoUIMessage[],
  messageId: string,
  part: DemoUIMessage['parts'][number]
): DemoUIMessage[] {
  return messages.map((message) =>
    message.id === messageId ? { ...message, parts: [...message.parts, part] } : message
  );
}

function appendTextChunk(
  messages: DemoUIMessage[],
  messageId: string,
  chunk: string
): DemoUIMessage[] {
  return messages.map((message) => {
    if (message.id !== messageId) return message;
    const last = message.parts[message.parts.length - 1];
    if (last?.type === 'text') {
      return {
        ...message,
        parts: [...message.parts.slice(0, -1), { ...last, text: last.text + chunk }]
      };
    }
    return { ...message, parts: [...message.parts, { type: 'text', text: chunk }] };
  });
}

function resolveToolOutput(
  messages: DemoUIMessage[],
  messageId: string,
  toolName: string,
  output: unknown
): DemoUIMessage[] {
  return messages.map((message) => {
    if (message.id !== messageId) return message;
    return {
      ...message,
      parts: message.parts.map((part) =>
        part.type === 'tool' && part.toolName === toolName ? { ...part, output } : part
      )
    };
  });
}

/** Turn a scripted turn into timed steps: reasoning, tool call, then streamed text. */
function buildSteps(turn: DemoTurn, assistantId: string): Step[] {
  const steps: Step[] = [
    {
      delay: 500,
      apply: (messages) => [
        ...messages,
        {
          id: assistantId,
          role: 'assistant',
          parts: [{ type: 'reasoning', text: turn.reasoning }]
        }
      ]
    }
  ];

  if (turn.tool) {
    const { name, input, output } = turn.tool;
    steps.push({
      delay: 400,
      apply: (messages) =>
        appendPart(messages, assistantId, { type: 'tool', toolName: name, input })
    });
    steps.push({
      delay: 900,
      apply: (messages) => resolveToolOutput(messages, assistantId, name, output)
    });
  }

  for (const chunk of chunkText(turn.text)) {
    steps.push({
      delay: 30,
      apply: (messages) => appendTextChunk(messages, assistantId, chunk)
    });
  }

  return steps;
}

function ToolMarker({ part }: { part: DemoToolPart }) {
  const running = part.output === undefined;

  return (
    <div className='flex flex-col gap-1.5'>
      <Marker>
        <MarkerIcon>
          <Icons.code />
        </MarkerIcon>
        {running ? (
          <MarkerContent className='shimmer'>Running {part.toolName}…</MarkerContent>
        ) : (
          <MarkerContent>
            Called <span className='text-foreground font-medium'>{part.toolName}</span>
          </MarkerContent>
        )}
      </Marker>
      {!running && part.output != null && (
        <Bubble variant='outline'>
          <BubbleContent>
            <pre className='overflow-x-auto font-mono text-xs'>
              {JSON.stringify(part.output, null, 2)}
            </pre>
          </BubbleContent>
        </Bubble>
      )}
    </div>
  );
}

export function AiChatDemo() {
  const [messages, setMessages] = useState<DemoUIMessage[]>(initialMessages);
  const [status, setStatus] = useState<DemoStatus>('ready');
  const turnIndexRef = useRef(0);
  const timersRef = useRef<number[]>([]);
  const mountedRef = useRef(true);

  const clearTimers = () => {
    timersRef.current.forEach((id) => window.clearTimeout(id));
    timersRef.current = [];
  };

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      clearTimers();
    };
  }, []);

  const runSteps = (steps: Step[], index: number) => {
    if (index >= steps.length) {
      setStatus('ready');
      return;
    }
    const step = steps[index];
    const id = window.setTimeout(() => {
      if (!mountedRef.current) return;
      setMessages(step.apply);
      if (index === 0) setStatus('streaming');
      runSteps(steps, index + 1);
    }, step.delay);
    timersRef.current.push(id);
  };

  const nextMessage = demoTurns[turnIndexRef.current];
  const isBusy = status === 'submitted' || status === 'streaming';

  const sendNext = () => {
    const turn = demoTurns[turnIndexRef.current];
    if (!turn || isBusy) return;

    const index = turnIndexRef.current;
    turnIndexRef.current += 1;
    setMessages((prev) => [
      ...prev,
      {
        id: 'user-' + index,
        role: 'user',
        parts: [{ type: 'text', text: turn.user }]
      }
    ]);
    setStatus('submitted');
    runSteps(buildSteps(turn, 'assistant-' + index), 0);
  };

  const restart = () => {
    clearTimers();
    turnIndexRef.current = 0;
    setMessages(initialMessages);
    setStatus('ready');
  };

  return (
    <div className='relative flex min-h-0 flex-1'>
      <div className='bg-card absolute inset-0 mx-auto flex w-full max-w-2xl flex-col overflow-hidden rounded-xl border'>
        <div className='flex shrink-0 items-center gap-2 border-b px-4 py-3'>
          <div className='bg-primary/10 text-primary flex size-8 items-center justify-center rounded-lg'>
            <Icons.sparkles className='size-4' />
          </div>
          <div className='min-w-0'>
            <p className='text-sm font-medium'>Release Assistant</p>
            <p className='text-muted-foreground text-xs'>Scripted demo · streamed locally</p>
          </div>
          <Badge variant='outline' className='ml-auto capitalize'>
            {status}
          </Badge>
        </div>

        <MessageScrollerProvider defaultScrollPosition='end' scrollPreviousItemPeek={64}>
          <MessageScroller className='min-h-0 flex-1'>
            <MessageScrollerViewport>
              <MessageScrollerContent className='px-4 py-4'>
                {messages.length === 0 ? (
                  <div className='text-muted-foreground flex flex-1 flex-col items-center justify-center gap-2 text-center text-sm'>
                    <Icons.sparkles className='size-8' />
                    <p>
                      Press <span className='text-foreground font-medium'>Send</span> to stream the
                      conversation.
                    </p>
                  </div>
                ) : (
                  messages.map((message) => {
                    const isUser = message.role === 'user';
                    return (
                      <MessageScrollerItem
                        key={message.id}
                        messageId={message.id}
                        scrollAnchor={isUser}
                      >
                        <Message align={isUser ? 'end' : 'start'}>
                          <MessageAvatar
                            className={cn(
                              'size-8 self-start',
                              isUser
                                ? 'bg-primary text-primary-foreground'
                                : 'bg-primary/10 text-primary'
                            )}
                          >
                            {isUser ? (
                              <Icons.user className='size-4' />
                            ) : (
                              <Icons.sparkles className='size-4' />
                            )}
                          </MessageAvatar>
                          <MessageContent>
                            {message.parts.map((part, i) => {
                              const key = `${message.id}-${i}`;
                              if (part.type === 'text') {
                                return (
                                  <Bubble
                                    key={key}
                                    variant={isUser ? 'default' : 'muted'}
                                    align={isUser ? 'end' : 'start'}
                                  >
                                    <BubbleContent className='whitespace-pre-wrap'>
                                      {part.text}
                                    </BubbleContent>
                                  </Bubble>
                                );
                              }
                              if (part.type === 'reasoning') {
                                return (
                                  <Marker key={key}>
                                    <MarkerIcon>
                                      <Icons.sparkles />
                                    </MarkerIcon>
                                    <MarkerContent className='italic'>{part.text}</MarkerContent>
                                  </Marker>
                                );
                              }
                              if (part.type === 'tool') {
                                return <ToolMarker key={key} part={part} />;
                              }
                              return null;
                            })}
                          </MessageContent>
                        </Message>
                      </MessageScrollerItem>
                    );
                  })
                )}

                {status === 'submitted' && (
                  <MessageScrollerItem messageId='pending'>
                    <Message align='start'>
                      <MessageAvatar className='bg-primary/10 text-primary size-8 self-start'>
                        <Icons.sparkles className='size-4' />
                      </MessageAvatar>
                      <MessageContent>
                        <Marker>
                          <MarkerContent className='shimmer'>Thinking…</MarkerContent>
                        </Marker>
                      </MessageContent>
                    </Message>
                  </MessageScrollerItem>
                )}
              </MessageScrollerContent>
            </MessageScrollerViewport>
            <MessageScrollerButton />
          </MessageScroller>
        </MessageScrollerProvider>

        <div className='flex shrink-0 items-center gap-2 border-t px-4 py-3'>
          <Button
            variant='outline'
            size='sm'
            onClick={restart}
            disabled={isBusy || messages.length === 0}
          >
            Restart
          </Button>
          <LoadingButton
            className='ml-auto'
            loading={isBusy}
            loadingLabel='Streaming response'
            disabled={!nextMessage}
            onClick={sendNext}
          >
            {nextMessage ? (
              <>
                <Icons.send className='size-4' /> Send next message
              </>
            ) : (
              'End of demo'
            )}
          </LoadingButton>
        </div>
      </div>
    </div>
  );
}