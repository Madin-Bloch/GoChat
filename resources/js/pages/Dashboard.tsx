import { useConnectionStatus, useEcho, useSocketId } from '@laravel/echo-react';
import { useForm } from '@inertiajs/react';
import { FormEvent, useEffect, useRef, useState } from 'react';

interface Props {
    user: { id: number; name: string; email: string };
}

interface Participant {
    id: number;
    name: string;
    email: string;
}

interface Conversation {
    id: number;
    participant_one: Participant;
    participant_two: Participant;
    unread_count: number;
    updated_at: string;
}

interface Message {
    id: number;
    content: string;
    sender: Participant;
    delivered_at: string | null;
    seen_at: string | null;
    created_at: string;
}

interface MessagePage {
    data: Message[];
    per_page: number;
    total: number;
}

interface BroadcastMessage {
    id: number;
    conversation_id: number;
    content: string;
    sender: Participant;
    delivered_at: string | null;
    seen_at: string | null;
    created_at: string;
    updated_at: string;
}

interface BroadcastUnreadCount {
    user_id: number;
    conversation_id: number;
    unread_count: number;
}

interface BroadcastMessagesDelivered {
    conversation_id: number;
    message_ids: number[];
    delivered_at: string;
}

interface BroadcastMessagesSeen {
    conversation_id: number;
    message_ids: number[];
    seen_at: string;
}

interface DiscoverUser {
    id: number;
    name: string;
    email: string;
}

function getXsrfToken() {
    const cookie = document.cookie.split('; ').find((item) => item.startsWith('XSRF-TOKEN='));
    return cookie ? decodeURIComponent(cookie.split('=')[1]) : '';
}

function initials(name: string) {
    return name
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase() ?? '')
        .join('');
}

function otherParticipant(conversation: Conversation, userId: number) {
    return conversation.participant_one.id === userId ? conversation.participant_two : conversation.participant_one;
}

function timestamp(value: string) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '';
    return new Intl.DateTimeFormat(undefined, { hour: 'numeric', minute: '2-digit' }).format(date);
}

function ReceiptStatus({ message }: { message: Message }) {
    if (message.seen_at !== null) {
        return (
            <span className="inline-flex items-center text-sky-500" aria-label="Seen" title="Seen">
                <svg viewBox="0 0 20 16" fill="none" className="h-3.5 w-4 shrink-0" aria-hidden="true">
                    <path
                        d="M1.5 8.5L5 12L11.5 4.5"
                        stroke="currentColor"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                    <path
                        d="M7.5 10.5L9.5 12L16.5 4.5"
                        stroke="currentColor"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
            </span>
        );
    }

    if (message.delivered_at !== null) {
        return (
            <span className="inline-flex items-center text-slate-500" aria-label="Delivered" title="Delivered">
                <svg viewBox="0 0 20 16" fill="none" className="h-3.5 w-4 shrink-0" aria-hidden="true">
                    <path
                        d="M1.5 8.5L5 12L11.5 4.5"
                        stroke="currentColor"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                    <path
                        d="M7.5 10.5L9.5 12L16.5 4.5"
                        stroke="currentColor"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
            </span>
        );
    }

    return (
        <span className="inline-flex items-center text-slate-500" aria-label="Sent" title="Sent">
            <svg viewBox="0 0 16 16" fill="none" className="size-3.5 shrink-0" aria-hidden="true">
                <path
                    d="M3 8.5L6.5 12L13 4.5"
                    stroke="currentColor"
                    strokeWidth="1.6"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                />
            </svg>
        </span>
    );
}

export default function Dashboard({ user }: Props) {
    const logout = useForm({});
    const [conversations, setConversations] = useState<Conversation[]>([]);
    const [selectedId, setSelectedId] = useState<number | null>(null);
    const [messages, setMessages] = useState<Message[]>([]);
    const [search, setSearch] = useState('');
    const [draft, setDraft] = useState('');
    const [loadingConversations, setLoadingConversations] = useState(true);
    const [loadingMessages, setLoadingMessages] = useState(false);
    const [sending, setSending] = useState(false);
    const [showNewChat, setShowNewChat] = useState(false);
    const [userSearch, setUserSearch] = useState('');
    const [discoverUsers, setDiscoverUsers] = useState<DiscoverUser[]>([]);
    const endRef = useRef<HTMLDivElement>(null);
    const conversationsRef = useRef<Conversation[]>([]);
    const messagesRef = useRef<Message[]>([]);
    const selectedIdRef = useRef<number | null>(null);
    const socketId = useSocketId();
    const socketIdRef = useRef<string | undefined>(socketId);
    const connectionStatus = useConnectionStatus();
    const initialDeliveredRef = useRef(false);

    useEffect(() => {
        conversationsRef.current = conversations;
    }, [conversations]);

    useEffect(() => {
        messagesRef.current = messages;
    }, [messages]);

    useEffect(() => {
        selectedIdRef.current = selectedId;
    }, [selectedId]);

    useEffect(() => {
        socketIdRef.current = socketId;
    }, [socketId]);

    async function loadConversations() {
        try {
            const response = await fetch('/api/conversations', {
                headers: { Accept: 'application/json' },
                credentials: 'same-origin',
            });
            if (!response.ok) throw new Error('Unable to load conversations');
            setConversations((await response.json()) as Conversation[]);
        } catch {
            setConversations((current) => current);
        } finally {
            setLoadingConversations(false);
        }
    }

    async function markAllDelivered() {
        try {
            await fetch('/api/conversations/delivered', {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': getXsrfToken(),
                    ...(socketIdRef.current ? { 'X-Socket-ID': socketIdRef.current } : {}),
                },
            });
        } catch {
            // Keep UI responsive if the network temporarily drops.
        }
    }

    async function markConversationDelivered(conversationId: number) {
        try {
            await fetch(`/api/conversations/${conversationId}/delivered`, {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': getXsrfToken(),
                    ...(socketIdRef.current ? { 'X-Socket-ID': socketIdRef.current } : {}),
                },
            });
        } catch {
            // Keep UI responsive if the network temporarily drops.
        }
    }

    async function markConversationRead(conversationId: number) {
        setConversations((current) =>
            current.map((conversation) =>
                conversation.id === conversationId && conversation.unread_count !== 0
                    ? { ...conversation, unread_count: 0 }
                    : conversation,
            ),
        );

        try {
            await fetch(`/api/conversations/${conversationId}/read`, {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': getXsrfToken(),
                    ...(socketIdRef.current ? { 'X-Socket-ID': socketIdRef.current } : {}),
                },
            });
        } catch {
            // Keep UI responsive if the network temporarily drops.
        }
    }

    useEcho<BroadcastMessage>(
        selectedId === null ? '' : `conversations.${selectedId}`,
        '.message.created',
        (incoming) => {
            if (incoming.conversation_id !== selectedId) return;
            setMessages((current) =>
                current.some((message) => message.id === incoming.id)
                    ? current
                    : [
                          ...current,
                          {
                              id: incoming.id,
                              content: incoming.content,
                              sender: incoming.sender,
                              delivered_at: incoming.delivered_at,
                              seen_at: incoming.seen_at,
                              created_at: incoming.created_at,
                          },
                      ],
            );
        },
        [selectedId],
    );

    useEcho<BroadcastMessagesDelivered>(
        selectedId === null ? '' : `conversations.${selectedId}`,
        '.messages.delivered',
        (incoming) => {
            if (incoming.conversation_id !== selectedId) return;
            const idSet = new Set(incoming.message_ids);
            setMessages((current) =>
                current.map((message) =>
                    idSet.has(message.id) && message.delivered_at === null
                        ? { ...message, delivered_at: incoming.delivered_at }
                        : message,
                ),
            );
        },
        [selectedId],
    );

    useEcho<BroadcastMessagesSeen>(
        selectedId === null ? '' : `conversations.${selectedId}`,
        '.messages.seen',
        (incoming) => {
            if (incoming.conversation_id !== selectedId) return;
            const idSet = new Set(incoming.message_ids);
            setMessages((current) =>
                current.map((message) =>
                    idSet.has(message.id)
                        ? {
                              ...message,
                              delivered_at: message.delivered_at ?? incoming.seen_at,
                              seen_at: message.seen_at ?? incoming.seen_at,
                          }
                        : message,
                ),
            );
        },
        [selectedId],
    );

    useEcho<BroadcastUnreadCount>(
        `users.${user.id}`,
        '.unread.updated',
        (incoming) => {
            if (incoming.user_id !== user.id) return;

            const isViewingConversation =
                incoming.conversation_id === selectedIdRef.current &&
                (typeof document === 'undefined' || document.visibilityState === 'visible');

            if (isViewingConversation && incoming.unread_count > 0) {
                void markConversationRead(incoming.conversation_id);
                return;
            }

            if (incoming.unread_count > 0) {
                void markConversationDelivered(incoming.conversation_id);
            }

            const exists = conversationsRef.current.some(
                (conversation) => conversation.id === incoming.conversation_id,
            );
            if (!exists) {
                void loadConversations();
                return;
            }

            setConversations((current) =>
                current.map((conversation) =>
                    conversation.id === incoming.conversation_id
                        ? { ...conversation, unread_count: incoming.unread_count }
                        : conversation,
                ),
            );
        },
        [user.id],
    );

    useEffect(() => {
        void loadConversations();
    }, []);

    useEffect(() => {
        if (!initialDeliveredRef.current || connectionStatus === 'connected') {
            initialDeliveredRef.current = true;
            void markAllDelivered();
        }
    }, [connectionStatus]);

    useEffect(() => {
        if (selectedId === null) {
            setMessages([]);
            return;
        }

        void markConversationRead(selectedId);
        setLoadingMessages(true);
        void fetch(`/api/conversations/${selectedId}/messages?page=1`, {
            headers: { Accept: 'application/json' },
            credentials: 'same-origin',
        })
            .then(async (response) => {
                if (!response.ok) throw new Error('Unable to load messages');
                return (await response.json()) as MessagePage;
            })
            .then((page) => setMessages(page.data ?? []))
            .catch(() => setMessages([]))
            .finally(() => setLoadingMessages(false));
    }, [selectedId]);

    useEffect(() => {
        function handleVisibilityChange() {
            if (document.visibilityState !== 'visible' || selectedIdRef.current === null) return;
            const active = conversationsRef.current.find((conversation) => conversation.id === selectedIdRef.current);
            const hasUnseen = messagesRef.current.some(
                (message) => message.sender.id !== user.id && message.seen_at === null,
            );
            if ((active && active.unread_count > 0) || hasUnseen) {
                void markConversationRead(selectedIdRef.current);
            }
        }

        document.addEventListener('visibilitychange', handleVisibilityChange);
        return () => document.removeEventListener('visibilitychange', handleVisibilityChange);
    }, [user.id]);

    useEffect(() => {
        endRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, [messages]);

    function openConversation(conversationId: number) {
        if (conversationId === selectedId) {
            const active = conversationsRef.current.find((conversation) => conversation.id === conversationId);
            if (active && active.unread_count > 0) {
                void markConversationRead(conversationId);
            }
            return;
        }
        setSelectedId(conversationId);
    }

    async function sendMessage(event: FormEvent) {
        event.preventDefault();
        if (selectedId === null || !draft.trim() || sending) return;

        setSending(true);
        try {
            const response = await fetch(`/api/conversations/${selectedId}/messages`, {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': getXsrfToken(),
                    ...(socketId ? { 'X-Socket-ID': socketId } : {}),
                },
                body: JSON.stringify({ content: draft }),
            });
            if (!response.ok) throw new Error('Unable to send message');
            const message = (await response.json()) as Message;
            setMessages((current) =>
                current.some((existing) => existing.id === message.id) ? current : [...current, message],
            );
            setDraft('');
        } finally {
            setSending(false);
        }
    }

    async function searchUsers(query: string) {
        setUserSearch(query);
        if (!showNewChat) return;

        try {
            const response = await fetch(`/api/users?q=${encodeURIComponent(query)}`, {
                headers: { Accept: 'application/json' },
                credentials: 'same-origin',
            });
            if (!response.ok) throw new Error('Unable to search users');
            setDiscoverUsers((await response.json()) as DiscoverUser[]);
        } catch {
            setDiscoverUsers([]);
        }
    }

    async function startConversation(userId: number) {
        const response = await fetch('/api/conversations', {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-XSRF-TOKEN': getXsrfToken(),
            },
            body: JSON.stringify({ user_id: userId }),
        });
        if (!response.ok) return;

        const conversation = (await response.json()) as Conversation;
        setConversations((current) =>
            current.some((existing) => existing.id === conversation.id) ? current : [conversation, ...current],
        );
        setSelectedId(conversation.id);
        setShowNewChat(false);
        setUserSearch('');
        setDiscoverUsers([]);
    }

    async function openNewChat() {
        setShowNewChat(true);
        setUserSearch('');
        try {
            const response = await fetch('/api/users', {
                headers: { Accept: 'application/json' },
                credentials: 'same-origin',
            });
            if (!response.ok) throw new Error('Unable to load users');
            setDiscoverUsers((await response.json()) as DiscoverUser[]);
        } catch {
            setDiscoverUsers([]);
        }
    }

    const filtered = conversations.filter((conversation) => {
        const participant = otherParticipant(conversation, user.id);
        const query = search.toLowerCase();
        return participant.name.toLowerCase().includes(query) || participant.email.toLowerCase().includes(query);
    });

    const selected = conversations.find((conversation) => conversation.id === selectedId) ?? null;
    const selectedParticipant = selected ? otherParticipant(selected, user.id) : null;

    return (
        <main className="h-dvh overflow-hidden bg-slate-100 text-slate-900">
            <div className="mx-auto flex h-full max-w-[1600px] bg-white md:p-4">
                <aside
                    className={`${selectedId === null ? 'flex' : 'hidden'} h-full w-full shrink-0 border-r border-slate-200 bg-white md:flex md:w-[350px] lg:w-[390px]`}
                >
                    <div className="flex h-full w-full flex-col">
                        <header className="flex h-16 items-center justify-between border-b border-slate-200 px-4">
                            <div className="flex min-w-0 items-center gap-3">
                                <div className="flex size-10 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-sm font-bold text-white">
                                    {initials(user.name)}
                                </div>
                                <div className="min-w-0">
                                    <p className="truncate text-sm font-semibold">{user.name}</p>
                                    <p className="truncate text-xs text-slate-500">{user.email}</p>
                                </div>
                            </div>
                            <div className="flex items-center gap-1">
                                <button
                                    type="button"
                                    onClick={openNewChat}
                                    className="rounded px-2 py-1 text-xs font-semibold text-emerald-700 hover:bg-emerald-50"
                                >
                                    New chat
                                </button>
                                <button
                                    type="button"
                                    onClick={() => logout.post('/logout')}
                                    className="rounded px-2 py-1 text-xs font-semibold text-slate-500 hover:bg-slate-100"
                                >
                                    Logout
                                </button>
                            </div>
                        </header>

                        <div className="p-3">
                            <input
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                                placeholder="Search conversations"
                                className="h-10 w-full rounded-lg bg-slate-100 px-4 text-sm outline-none focus:ring-2 focus:ring-emerald-500/20"
                            />
                        </div>

                        <div className="flex-1 overflow-y-auto">
                            {loadingConversations ? (
                                <p className="px-4 py-6 text-sm text-slate-500">Loading conversations...</p>
                            ) : filtered.length === 0 ? (
                                <div className="px-6 py-10 text-center">
                                    <p className="text-sm font-medium">No conversations</p>
                                    <p className="mt-1 text-xs text-slate-500">Your private chats will appear here.</p>
                                </div>
                            ) : (
                                filtered.map((conversation) => {
                                    const participant = otherParticipant(conversation, user.id);
                                    const unreadCount = conversation.unread_count ?? 0;
                                    return (
                                        <button
                                            type="button"
                                            key={conversation.id}
                                            onClick={() => openConversation(conversation.id)}
                                            className={`flex w-full items-center gap-3 border-b border-slate-100 px-4 py-3 text-left hover:bg-slate-50 ${selectedId === conversation.id ? 'bg-emerald-50' : ''}`}
                                        >
                                            <div className="flex size-11 shrink-0 items-center justify-center rounded-full bg-slate-200 text-sm font-bold text-slate-700">
                                                {initials(participant.name)}
                                            </div>
                                            <div className="min-w-0 flex-1">
                                                <p className="truncate text-sm font-semibold">{participant.name}</p>
                                                <p className="truncate text-xs text-slate-500">{participant.email}</p>
                                            </div>
                                            {unreadCount > 0 && (
                                                <span
                                                    aria-label={`${unreadCount} unread messages`}
                                                    className="inline-flex min-w-6 shrink-0 items-center justify-center rounded-full bg-emerald-600 px-2 py-0.5 text-xs font-semibold text-white"
                                                >
                                                    {unreadCount}
                                                </span>
                                            )}
                                        </button>
                                    );
                                })
                            )}
                        </div>
                    </div>
                </aside>

                <section
                    className={`${selectedId === null ? 'hidden' : 'flex'} min-w-0 flex-1 flex-col bg-[#efeae2] md:flex`}
                >
                    {selected && selectedParticipant ? (
                        <>
                            <header className="flex h-16 shrink-0 items-center gap-3 border-b border-slate-200 bg-white px-3">
                                <button
                                    type="button"
                                    onClick={() => setSelectedId(null)}
                                    className="size-9 rounded-full text-slate-600 hover:bg-slate-100 md:hidden"
                                    aria-label="Back"
                                >
                                    ←
                                </button>
                                <div className="flex size-10 shrink-0 items-center justify-center rounded-full bg-slate-200 text-sm font-bold">
                                    {initials(selectedParticipant.name)}
                                </div>
                                <div className="min-w-0">
                                    <p className="truncate text-sm font-semibold">{selectedParticipant.name}</p>
                                    <p className="truncate text-xs text-slate-500">{selectedParticipant.email}</p>
                                </div>
                            </header>

                            <div className="flex-1 overflow-y-auto px-3 py-4 sm:px-6">
                                {loadingMessages ? (
                                    <p className="text-center text-sm text-slate-500">Loading messages...</p>
                                ) : messages.length === 0 ? (
                                    <div className="flex h-full items-center justify-center">
                                        <p className="rounded-lg bg-white px-4 py-2 text-xs text-slate-500 shadow-sm">
                                            No messages yet. Start the conversation.
                                        </p>
                                    </div>
                                ) : (
                                    <div className="mx-auto flex max-w-3xl flex-col gap-1.5">
                                        {messages.map((message) => {
                                            const own = message.sender.id === user.id;
                                            return (
                                                <div
                                                    key={message.id}
                                                    className={`flex ${own ? 'justify-end' : 'justify-start'}`}
                                                >
                                                    <div
                                                        className={`max-w-[82%] rounded-lg px-3 py-2 shadow-sm sm:max-w-[70%] ${own ? 'rounded-tr-none bg-[#d9fdd3]' : 'rounded-tl-none bg-white'}`}
                                                    >
                                                        <p className="whitespace-pre-wrap break-words text-sm">
                                                            {message.content}
                                                        </p>
                                                        <div className="mt-1 flex items-center justify-end gap-1 text-[10px] text-slate-500">
                                                            <span>{timestamp(message.created_at)}</span>
                                                            {own && <ReceiptStatus message={message} />}
                                                        </div>
                                                    </div>
                                                </div>
                                            );
                                        })}
                                        <div ref={endRef} />
                                    </div>
                                )}
                            </div>

                            <form
                                onSubmit={sendMessage}
                                className="flex shrink-0 gap-2 border-t border-slate-200 bg-white p-3"
                            >
                                <input
                                    value={draft}
                                    onChange={(event) => setDraft(event.target.value)}
                                    placeholder="Type a message"
                                    className="h-11 min-w-0 flex-1 rounded-full border border-slate-200 bg-slate-50 px-4 text-sm outline-none focus:border-emerald-500"
                                />
                                <button
                                    type="submit"
                                    disabled={sending || !draft.trim()}
                                    className="h-11 rounded-full bg-emerald-600 px-5 text-sm font-semibold text-white disabled:opacity-50"
                                >
                                    Send
                                </button>
                            </form>
                        </>
                    ) : (
                        <div className="hidden h-full items-center justify-center p-8 md:flex">
                            <div className="max-w-sm text-center">
                                <h2 className="text-xl font-semibold">ChatGo</h2>
                                <p className="mt-2 text-sm text-slate-500">Select a conversation to start chatting.</p>
                            </div>
                        </div>
                    )}
                </section>

                {showNewChat && (
                    <aside className="fixed inset-0 z-50 flex items-center justify-center bg-black/30">
                        <div className="w-full max-w-md rounded-lg bg-white p-4 shadow-lg">
                            <header className="flex items-center justify-between">
                                <h2 className="text-lg font-semibold">New Chat</h2>
                                <button
                                    type="button"
                                    onClick={() => setShowNewChat(false)}
                                    className="rounded-full p-2 text-slate-600 hover:bg-slate-100"
                                    aria-label="Close"
                                >
                                    ×
                                </button>
                            </header>

                            <div className="mt-4">
                                <input
                                    value={userSearch}
                                    onChange={(event) => searchUsers(event.target.value)}
                                    placeholder="Search users"
                                    className="h-10 w-full rounded-lg bg-slate-100 px-4 text-sm outline-none focus:ring-2 focus:ring-emerald-500/20"
                                />
                            </div>

                            <div className="mt-2 max-h-[400px] overflow-y-auto">
                                {discoverUsers.length === 0 ? (
                                    <p className="px-4 py-6 text-center text-sm text-slate-500">No users found</p>
                                ) : (
                                    discoverUsers.map((discoverUser) => (
                                        <button
                                            key={discoverUser.id}
                                            onClick={() => startConversation(discoverUser.id)}
                                            className="flex w-full items-center gap-3 rounded-lg p-3 text-left hover:bg-slate-50"
                                        >
                                            <div className="flex size-10 shrink-0 items-center justify-center rounded-full bg-slate-200 text-sm font-bold text-slate-700">
                                                {initials(discoverUser.name)}
                                            </div>
                                            <div className="min-w-0 flex-1">
                                                <p className="truncate text-sm font-semibold">{discoverUser.name}</p>
                                                <p className="truncate text-xs text-slate-500">{discoverUser.email}</p>
                                            </div>
                                        </button>
                                    ))
                                )}
                            </div>
                        </div>
                    </aside>
                )}
            </div>
        </main>
    );
}
