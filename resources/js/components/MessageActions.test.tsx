import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vite-plus/test';
import { DeleteMessageModal, MessageActionsMenu, MessageInlineEditor } from './MessageActions';

describe('MessageActionsMenu', () => {
    it('shows Reply, Edit, and Delete options for own non-deleted messages', () => {
        const html = renderToStaticMarkup(
            <MessageActionsMenu own={true} visible={true} onReply={vi.fn()} onEdit={vi.fn()} onDelete={vi.fn()} />,
        );

        expect(html).toContain('aria-label="Message actions"');
        expect(html).toContain('aria-label="Reply to message"');
        expect(html).toContain('aria-label="Edit message"');
        expect(html).toContain('aria-label="Delete message"');
    });

    it('shows Reply and Delete (for me) and hides Edit for incoming messages', () => {
        const html = renderToStaticMarkup(
            <MessageActionsMenu own={false} visible={true} onReply={vi.fn()} onDelete={vi.fn()} />,
        );

        expect(html).toContain('aria-label="Reply to message"');
        expect(html).toContain('aria-label="Delete message"');
        expect(html).not.toContain('aria-label="Edit message"');
    });

    it('hides Reply and Edit on messages already deleted for everyone', () => {
        const html = renderToStaticMarkup(
            <MessageActionsMenu
                own={true}
                deleted={true}
                visible={true}
                onReply={vi.fn()}
                onEdit={vi.fn()}
                onDelete={vi.fn()}
            />,
        );

        expect(html).not.toContain('aria-label="Reply to message"');
        expect(html).not.toContain('aria-label="Edit message"');
        expect(html).toContain('aria-label="Delete message"');
    });
});

describe('MessageInlineEditor', () => {
    it('renders existing content in an editable input with Save and Cancel actions', () => {
        const html = renderToStaticMarkup(
            <MessageInlineEditor
                draft="Original text to edit"
                saving={false}
                error={null}
                onChange={vi.fn()}
                onSave={vi.fn()}
                onCancel={vi.fn()}
            />,
        );

        expect(html).toContain('aria-label="Edit message content"');
        expect(html).toContain('Original text to edit');
        expect(html).toContain('>Save<');
        expect(html).toContain('>Cancel<');
    });

    it('disables Save while saving or blank and renders validation errors', () => {
        const savingHtml = renderToStaticMarkup(
            <MessageInlineEditor
                draft="Updated text"
                saving={true}
                error={null}
                onChange={vi.fn()}
                onSave={vi.fn()}
                onCancel={vi.fn()}
            />,
        );
        expect(savingHtml).toContain('Saving...');
        expect(savingHtml).toContain('disabled=""');

        const errorHtml = renderToStaticMarkup(
            <MessageInlineEditor
                draft="   "
                saving={false}
                error="The content field is required."
                onChange={vi.fn()}
                onSave={vi.fn()}
                onCancel={vi.fn()}
            />,
        );
        expect(errorHtml).toContain('role="alert"');
        expect(errorHtml).toContain('The content field is required.');
        expect(errorHtml).toContain('disabled=""');
    });
});

describe('DeleteMessageModal', () => {
    it('shows both Delete for me and Delete for everyone for own messages', () => {
        const html = renderToStaticMarkup(
            <DeleteMessageModal
                own={true}
                messageContent="Message to remove"
                deletingMode={null}
                error={null}
                onDeleteForMe={vi.fn()}
                onDeleteForEveryone={vi.fn()}
                onCancel={vi.fn()}
            />,
        );

        expect(html).toContain('role="dialog"');
        expect(html).toContain('Delete message?');
        expect(html).toContain('Message to remove');
        expect(html).toContain('>Cancel<');
        expect(html).toContain('>Delete for me<');
        expect(html).toContain('>Delete for everyone<');
    });

    it('shows only Delete for me on incoming messages', () => {
        const html = renderToStaticMarkup(
            <DeleteMessageModal
                own={false}
                messageContent="Incoming text"
                deletingMode={null}
                error={null}
                onDeleteForMe={vi.fn()}
                onCancel={vi.fn()}
            />,
        );

        expect(html).toContain('>Delete for me<');
        expect(html).not.toContain('>Delete for everyone<');
    });

    it('renders placeholder preview when already deleted for everyone and handles errors', () => {
        const html = renderToStaticMarkup(
            <DeleteMessageModal
                own={true}
                alreadyDeletedForEveryone={true}
                messageContent=""
                deletingMode="me"
                error="Unable to delete message."
                onDeleteForMe={vi.fn()}
                onCancel={vi.fn()}
            />,
        );

        expect(html).toContain('This message was deleted');
        expect(html).toContain('Deleting...');
        expect(html).toContain('disabled=""');
        expect(html).toContain('role="alert"');
        expect(html).toContain('Unable to delete message.');
        expect(html).not.toContain('Delete for everyone');
    });
});
