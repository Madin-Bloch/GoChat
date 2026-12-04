import { useEffect, useRef } from 'react';

interface MessageActionsMenuProps {
    own: boolean;
    deleted?: boolean;
    visible: boolean;
    onReply: () => void;
    onEdit?: () => void;
    onDelete?: () => void;
}

export function MessageActionsMenu({
    own,
    deleted = false,
    visible,
    onReply,
    onEdit,
    onDelete,
}: MessageActionsMenuProps) {
    return (
        <div
            role="toolbar"
            aria-label="Message actions"
            className={`flex shrink-0 items-center gap-0.5 rounded-full border border-slate-200/90 bg-white p-0.5 shadow-sm transition-opacity ${
                visible
                    ? 'opacity-100'
                    : 'pointer-events-none opacity-0 group-hover:pointer-events-auto group-hover:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100'
            }`}
        >
            {!deleted && (
                <button
                    type="button"
                    onClick={(event) => {
                        event.stopPropagation();
                        onReply();
                    }}
                    aria-label="Reply to message"
                    title="Reply"
                    className="flex size-7 items-center justify-center rounded-full text-slate-500 transition hover:bg-blue-50 hover:text-blue-600 focus:bg-blue-50 focus:text-blue-600 focus:outline-none"
                >
                    <svg viewBox="0 0 20 20" fill="none" className="size-3.5" aria-hidden="true">
                        <path
                            d="M8.5 5.5L4 10L8.5 14.5M4.5 10H12C14.7614 10 17 12.2386 17 15V15.5"
                            stroke="currentColor"
                            strokeWidth="1.7"
                            strokeLinecap="round"
                            strokeLinejoin="round"
                        />
                    </svg>
                </button>
            )}

            {own && !deleted && onEdit && (
                <button
                    type="button"
                    onClick={(event) => {
                        event.stopPropagation();
                        onEdit();
                    }}
                    aria-label="Edit message"
                    title="Edit"
                    className="flex size-7 items-center justify-center rounded-full text-slate-500 transition hover:bg-blue-50 hover:text-blue-600 focus:bg-blue-50 focus:text-blue-600 focus:outline-none"
                >
                    <svg viewBox="0 0 20 20" fill="none" className="size-3.5" aria-hidden="true">
                        <path
                            d="M13.586 3.586a2 2 0 1 1 2.828 2.828l-9.192 9.192-3.536.707.707-3.536 9.193-9.191Z"
                            stroke="currentColor"
                            strokeWidth="1.6"
                            strokeLinecap="round"
                            strokeLinejoin="round"
                        />
                    </svg>
                </button>
            )}

            {onDelete && (
                <button
                    type="button"
                    onClick={(event) => {
                        event.stopPropagation();
                        onDelete();
                    }}
                    aria-label="Delete message"
                    title="Delete"
                    className="flex size-7 items-center justify-center rounded-full text-slate-500 transition hover:bg-red-50 hover:text-red-600 focus:bg-red-50 focus:text-red-600 focus:outline-none"
                >
                    <svg viewBox="0 0 20 20" fill="none" className="size-3.5" aria-hidden="true">
                        <path
                            d="M4.5 6h11m-9 0V4.75A1.25 1.25 0 0 1 7.75 3.5h4.5A1.25 1.25 0 0 1 13.5 4.75V6m-6 3v5.5m3-5.5v5.5m3-5.5v5.5M5.75 6l.75 9.75A1.5 1.5 0 0 0 8 17h4a1.5 1.5 0 0 0 1.5-1.25L14.25 6"
                            stroke="currentColor"
                            strokeWidth="1.6"
                            strokeLinecap="round"
                            strokeLinejoin="round"
                        />
                    </svg>
                </button>
            )}
        </div>
    );
}

interface MessageInlineEditorProps {
    draft: string;
    saving: boolean;
    error: string | null;
    onChange: (value: string) => void;
    onSave: () => void;
    onCancel: () => void;
}

export function MessageInlineEditor({ draft, saving, error, onChange, onSave, onCancel }: MessageInlineEditorProps) {
    const inputRef = useRef<HTMLTextAreaElement>(null);

    useEffect(() => {
        const element = inputRef.current;
        if (!element) return;
        element.focus();
        const length = element.value.length;
        element.setSelectionRange(length, length);
    }, []);

    return (
        <div onClick={(event) => event.stopPropagation()} className="min-w-[210px] space-y-2 sm:min-w-[260px]">
            <textarea
                ref={inputRef}
                rows={2}
                value={draft}
                disabled={saving}
                onChange={(event) => onChange(event.target.value)}
                onKeyDown={(event) => {
                    if (event.key === 'Escape') {
                        event.preventDefault();
                        onCancel();
                    } else if (event.key === 'Enter' && !event.shiftKey) {
                        event.preventDefault();
                        if (draft.trim() && !saving) {
                            onSave();
                        }
                    }
                }}
                aria-label="Edit message content"
                className="w-full resize-none rounded-xl border border-blue-200 bg-white px-3 py-2 text-sm text-slate-900 outline-none focus:border-blue-400 focus:ring-2 focus:ring-blue-300/40 disabled:opacity-70"
            />
            {error && (
                <p role="alert" className="rounded-md bg-red-50 px-2 py-1 text-[11px] font-medium text-red-700">
                    {error}
                </p>
            )}
            <div className="flex items-center justify-end gap-1.5">
                <button
                    type="button"
                    onClick={onCancel}
                    disabled={saving}
                    className="rounded-lg bg-blue-700/60 px-2.5 py-1 text-xs font-medium text-white transition hover:bg-blue-700/80 disabled:opacity-50"
                >
                    Cancel
                </button>
                <button
                    type="button"
                    onClick={onSave}
                    disabled={saving || !draft.trim()}
                    className="rounded-lg bg-white px-3 py-1 text-xs font-semibold text-blue-700 shadow-xs transition hover:bg-blue-50 disabled:opacity-50"
                >
                    {saving ? 'Saving...' : 'Save'}
                </button>
            </div>
        </div>
    );
}

interface DeleteMessageModalProps {
    own: boolean;
    alreadyDeletedForEveryone?: boolean;
    messageContent: string;
    deletingMode: 'me' | 'everyone' | null;
    error: string | null;
    onDeleteForMe: () => void;
    onDeleteForEveryone?: () => void;
    onCancel: () => void;
}

export function DeleteMessageModal({
    own,
    alreadyDeletedForEveryone = false,
    messageContent,
    deletingMode,
    error,
    onDeleteForMe,
    onDeleteForEveryone,
    onCancel,
}: DeleteMessageModalProps) {
    const busy = deletingMode !== null;
    const canDeleteForEveryone = own && !alreadyDeletedForEveryone && Boolean(onDeleteForEveryone);

    useEffect(() => {
        function handleKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape' && !busy) {
                onCancel();
            }
        }
        window.addEventListener('keydown', handleKeyDown);
        return () => window.removeEventListener('keydown', handleKeyDown);
    }, [busy, onCancel]);

    return (
        <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="delete-message-title"
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-2xs"
        >
            <div className="w-full max-w-sm rounded-2xl border border-slate-200 bg-white p-5 shadow-2xl">
                <h2 id="delete-message-title" className="text-base font-bold text-slate-900">
                    Delete message?
                </h2>
                <p className="mt-1 text-xs text-slate-500">
                    {canDeleteForEveryone
                        ? 'Choose whether to remove this message for everyone or only from your chat view.'
                        : alreadyDeletedForEveryone
                          ? 'This deleted message placeholder will be removed from your chat view.'
                          : 'This message will be removed from your chat view. Other participants will still see it.'}
                </p>

                <div className="mt-3 rounded-xl border border-slate-200/80 bg-slate-50 px-3 py-2">
                    <p
                        className={`line-clamp-2 break-words text-xs ${
                            alreadyDeletedForEveryone ? 'italic text-slate-500' : 'text-slate-700'
                        }`}
                    >
                        {alreadyDeletedForEveryone ? 'This message was deleted' : messageContent}
                    </p>
                </div>

                {error && (
                    <p role="alert" className="mt-3 rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700">
                        {error}
                    </p>
                )}

                <div className="mt-4 flex flex-wrap items-center justify-end gap-2">
                    <button
                        type="button"
                        onClick={onCancel}
                        disabled={busy}
                        className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
                    >
                        Cancel
                    </button>
                    <button
                        type="button"
                        onClick={onDeleteForMe}
                        disabled={busy}
                        className={`rounded-xl px-3.5 py-2 text-xs font-semibold transition disabled:opacity-50 ${
                            canDeleteForEveryone
                                ? 'border border-blue-200 bg-blue-50 text-blue-700 hover:bg-blue-100'
                                : 'bg-red-600 text-white shadow-xs hover:bg-red-700'
                        }`}
                    >
                        {deletingMode === 'me' ? 'Deleting...' : 'Delete for me'}
                    </button>
                    {canDeleteForEveryone && (
                        <button
                            type="button"
                            onClick={onDeleteForEveryone}
                            disabled={busy}
                            className="rounded-xl bg-red-600 px-3.5 py-2 text-xs font-semibold text-white shadow-xs transition hover:bg-red-700 disabled:opacity-50"
                        >
                            {deletingMode === 'everyone' ? 'Deleting...' : 'Delete for everyone'}
                        </button>
                    )}
                </div>
            </div>
        </div>
    );
}
