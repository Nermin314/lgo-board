import '../css/app.css';
import { createInertiaApp, socketId } from '@inertiajs/react';
import { echo as liveTransport } from '@inertiajs/react/echo';
import { configureEcho, echo } from '@laravel/echo-react';

declare global {
    interface Window {
        // Set by the root view from the server's config, so one build runs anywhere.
        reverb: { key: string; host: string; port: number; tls: boolean } | null;
    }
}

const reverb = window.reverb;
if (reverb) {
    configureEcho({
        broadcaster: 'reverb',
        key: reverb.key,
        wsHost: reverb.host,
        wsPort: reverb.port,
        wssPort: reverb.port,
        forceTLS: reverb.tls,
        enabledTransports: ['ws', 'wss'],
        namespace: false,
    });
    // Lets the server leave the sender's own tab out of a broadcast.
    socketId.resolveUsing(() => echo().socketId());
}

void createInertiaApp({
    serverHead: true,
    live: reverb ? liveTransport() : undefined,
    progress: {
        color: '#F53003',
    },
});
