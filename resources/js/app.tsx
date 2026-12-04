import '../css/app.css';
import { configureEcho, echo } from '@laravel/echo-react';
import { createInertiaApp, socketId } from '@inertiajs/react';

if (typeof window !== 'undefined') {
    configureEcho({
        broadcaster: 'pusher',
        key: import.meta.env.VITE_REVERB_APP_KEY,
        wsHost: import.meta.env.VITE_REVERB_HOST,
        wsPort: Number(import.meta.env.VITE_REVERB_PORT ?? '8080'),
        wssPort: Number(import.meta.env.VITE_REVERB_PORT ?? '8080'),
        forceTLS: import.meta.env.VITE_REVERB_SCHEME === 'https',
        cluster: '',
        enabledTransports: ['ws', 'wss'],
        namespace: false,
        channelAuthorization: {
            endpoint: '/broadcasting/auth',
            transport: 'ajax',
            headersProvider: () => ({
                Accept: 'application/json',
                'X-XSRF-TOKEN': decodeURIComponent(
                    document.cookie
                        .split('; ')
                        .find((cookie) => cookie.startsWith('XSRF-TOKEN='))
                        ?.split('=')[1] ?? '',
                ),
            }),
        },
    });
    socketId.resolveUsing(() => echo().socketId());
}

void createInertiaApp({
    serverHead: true,
    progress: { color: '#F53003' },
});
