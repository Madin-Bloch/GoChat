# ChatGo

ChatGo is a private one-to-one chat application built with Laravel for Go v0.1.1, PostgreSQL, React, TypeScript, Inertia, Tailwind CSS, Laravel Echo, Pusher JS, and Reverb.

## Features

- Session-based user registration, login, and logout
- BCrypt password hashing
- Private conversations with exactly two participants
- Conversation and message database models
- JSON APIs for users, conversations, and messages
- Conversation search and real-time private chat channels
- 20-message pagination
- Laravel Echo/Reverb message broadcasting
- Participant-only channel authorization
- Responsive WhatsApp-style chat interface

## Database design

### Conversations

The `conversations` table contains:

- `id`
- `participant_one_id`
- `participant_two_id`
- `created_at`
- `updated_at`

Participant IDs are normalized in ascending order. A check constraint requires `participant_one_id < participant_two_id`, and a unique constraint prevents duplicate private conversations.

Both participant foreign keys reference `users.id` and use cascade deletion.

### Messages

The `messages` table contains:

- `id`
- `conversation_id`
- `sender_id`
- `content`
- `created_at`
- `updated_at`

Foreign keys reference `conversations.id` and `users.id`. The message history index is `(conversation_id, created_at, id)`.

## API routes

### Users

- `GET /api/users?q=name-or-email`

Returns users other than the authenticated user. It is used by the New Chat dialog.

### Conversations

- `GET /api/conversations`
- `POST /api/conversations`
- `GET /api/conversations/{conversation}`

Creating a conversation with `{"user_id":42}` returns `201` for a new conversation or `200` for an existing conversation.

### Messages

- `GET /api/conversations/{conversation}/messages?page=1`
- `POST /api/conversations/{conversation}/messages`

Message creation uses `{"content":"Hello"}`. Lists are ordered by `created_at` and `id`, with 20 messages per page.

## Installation

### Requirements

- Go 1.27 or newer
- Node.js 22.18 or newer
- npm 10 or newer
- PostgreSQL 16 or newer
- Laravel Go CLI or `laravel` launcher

### Setup

1. Clone the repository:

```bash
git clone https://github.com/MadinBloch/Laravel-Go.git
cd Laravel-Go
```

2. Install PHP-independent Go dependencies:

```bash
go mod download
```

3. Install frontend dependencies:

```bash
npm install
```

4. Create the local environment file:

```bash
cp .env.example .env
```

Generate an application key when your framework command supports key generation:

```bash
go run . key:generate
```

If `key:generate` is unavailable, set a valid Laravel encrypted value manually in `APP_KEY`.

5. Configure PostgreSQL in `.env`:

```ini
APP_URL=http://localhost:8000
DATABASE_URL=postgres://postgres:your_password@127.0.0.1:5432/laravelgo
DB_READ_HOSTS=
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
```

Create the database if needed:

```sql
CREATE DATABASE laravelgo;
```

6. Run migrations:

```bash
go run . migrate
```

or, if the Laravel Go CLI is installed:

```bash
laravel migrate
```

7. Configure Reverb in `.env`:

```ini
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=chatgo-local
REVERB_APP_KEY=chatgo-local-key
REVERB_APP_SECRET=chatgo-local-secret
REVERB_HOST=localhost
REVERB_PORT=8080
REVERB_SCHEME=http

VITE_REVERB_APP_KEY="${REVERB_APP_KEY}"
VITE_REVERB_HOST="${REVERB_HOST}"
VITE_REVERB_PORT="${REVERB_PORT}"
VITE_REVERB_SCHEME="${REVERB_SCHEME}"
```

## Running locally

Open three terminals:

```bash
npm run dev
```

```bash
laravel reverb:start --debug
```

```bash
go run . queue:work
```

Alternatively, `npm run dev` starts the server, Vite, and queue worker, but Reverb must still run separately:

```bash
laravel reverb:start --debug
```

Open:

- Application: `http://localhost:8000`
- Reverb WebSocket: `ws://localhost:8080`
- Vite: `http://localhost:5173`

## Create accounts and test chat

1. Open `http://localhost:8000/register` in one browser.
2. Register User A.
3. Open an incognito/private window.
4. Register User B.
5. In User A's dashboard, click **New chat**.
6. Search for User B and open the conversation.
7. Repeat in User B's window.
8. Send a message from either window.

The other participant should receive it immediately if Reverb is running and private-channel authorization succeeds.

## Real-time setup

Echo is configured in `resources/js/app.tsx` using Pusher-compatible Reverb settings.

Private channels use:

```text
conversations.{conversation_id}
```

Laravel adds the `private-` prefix during authorization. Therefore, conversation 4 uses:

```text
private-conversations.4
```

Channel authorization is implemented in `routes/channels.go`. It allows only:

- `participant_one_id == authenticated_user_id`
- `participant_two_id == authenticated_user_id`

Incoming events listen for:

```text
.message.created
```

The leading dot preserves the exact dotted event name used by Laravel.

## Testing

Run all Go tests:

```bash
go test ./...
```

Run focused message tests:

```bash
go test ./tests/feature -run Message
```

Run focused channel authorization tests:

```bash
go test ./tests/feature -run Broadcast
```

Run frontend verification:

```bash
npm run types:check
npm run check
npm run build
```

Run Go static analysis:

```bash
go vet ./...
```

## Troubleshooting

### Reverb connection refused

Reverb is not running or is bound to a different port.

```bash
laravel reverb:start --debug
```

Verify `REVERB_PORT=8080` and `VITE_REVERB_PORT=8080` match.

### Broadcast authorization is 400

Send Pusher-style form fields:

```text
socket_id
channel_name
```

The frontend must use `channelAuthorization` with AJAX transport and include the session's XSRF cookie header.

### Broadcast authorization is 419

The session/XSRF token is missing or stale.

- Refresh the page
- Log in again
- Confirm `XSRF-TOKEN` exists in browser cookies
- Confirm `X-XSRF-TOKEN` is sent with authorization and message requests

### Broadcast authorization is 403

The logged-in user is not a participant in the conversation.

### Messages save but do not appear

Check that:

1. Reverb is running
2. `BROADCAST_CONNECTION=reverb`
3. The queue worker is running
4. Both users selected the same conversation ID
5. The browser listens for `.message.created`
6. Browser Console and Reverb `--debug` show an active private subscription
