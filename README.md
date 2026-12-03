# ChatGo

ChatGo is a real-time one-to-one chat application built with Laravel for Go v0.1.1, PostgreSQL, React, TypeScript, Inertia, Tailwind CSS, Laravel Echo, Pusher JS, and Reverb.

## Features

- Session-based registration, login, and logout
- BCrypt password hashing
- Private two-user conversations
- Conversation and message PostgreSQL models
- Paginated message history
- Real-time private message broadcasts
- Participant-only WebSocket channel authorization
- Search and create private conversations
- Responsive chat interface

## Stack

- Laravel for Go v0.1.1
- PostgreSQL
- React 19
- TypeScript
- Inertia v3
- Tailwind CSS v4
- Laravel Echo / Pusher JS
- Reverb WebSocket server

## Requirements

- Go 1.27+
- Node.js 22.18+ or compatible Node 24/26
- npm
- PostgreSQL
- Laravel Go CLI or `laravel` command

## Installation

```bash
git clone https://github.com/MadinBloch/Laravel-Go.git
cd Laravel-Go
go mod download
npm install
cp .env.example .env
```

Configure PostgreSQL:

```ini
APP_URL=http://localhost:8000
DATABASE_URL=postgres://postgres:your_password@127.0.0.1:5432/laravelgo
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
```

Configure Reverb:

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

Run migrations:

```bash
go run . migrate
```

## Run the application

Terminal 1:

```bash
npm run dev
```

Terminal 2:

```bash
laravel reverb:start --debug
```

Open `http://localhost:8000`.

## Test private chat

1. Register User A.
2. Open an incognito window and register User B.
3. Click **New chat** in User A's dashboard.
4. Search for User B and open the conversation.
5. Repeat in User B's browser/session.
6. Send a message from either session.

## API routes

```text
GET  /api/users?q=name-or-email
GET  /api/conversations
POST /api/conversations
GET  /api/conversations/{conversation}
GET  /api/conversations/{conversation}/messages?page=1
POST /api/conversations/{conversation}/messages
POST /broadcasting/auth
```

## Realtime channel

Each private conversation subscribes to:

```text
conversations.{conversation_id}
```

Laravel Echo authorizes the private channel through `/broadcasting/auth`. Only the two conversation participants may subscribe.

Broadcast event:

```text
.message.created
```

## Verification

```bash
go test ./...
go vet ./...
npm run types:check
npm run check
npm run build
```

For complete setup, database, API, WebSocket, troubleshooting, and testing details, see [CHATGO.md](CHATGO.md).

## License

MIT
