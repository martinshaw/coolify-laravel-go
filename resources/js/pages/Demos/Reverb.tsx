import { Form } from '@inertiajs/react';
import { useEchoPublic } from '@laravel/echo-react';
import { useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface Props {
    broadcastConnection: string;
    reverbURL: string;
    reverbAppID: string;
    reverbKeyConfigured: boolean;
}

type PingPayload = {
    message: string;
    sent_at: string;
};

export default function Reverb({ broadcastConnection, reverbURL, reverbAppID, reverbKeyConfigured }: Props) {
    const [pings, setPings] = useState<PingPayload[]>([]);
    const [status, setStatus] = useState('Listening on public channel demo for .demo.ping');

    useEchoPublic<PingPayload>('demo', '.demo.ping', (event) => {
        setPings((current) => [event, ...current].slice(0, 20));
        setStatus(`Received ping at ${new Date().toLocaleTimeString()}`);
    });

    return (
        <AppLayout>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Reverb demo</h1>
                <p className="mt-1 text-sm text-zinc-600">
                    Dispatch a broadcast event, let the queue deliver it to Reverb, and receive it here via Echo.
                </p>
            </div>

            <dl className="mb-6 grid gap-3 rounded-md border border-zinc-200 bg-white px-4 py-4 text-sm sm:grid-cols-2">
                <div>
                    <dt className="font-medium text-zinc-700">BROADCAST_CONNECTION</dt>
                    <dd className={broadcastConnection === 'reverb' ? 'text-emerald-700' : 'text-amber-700'}>
                        {broadcastConnection}
                    </dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">Reverb URL</dt>
                    <dd className="font-mono text-xs text-zinc-600">{reverbURL || 'not configured'}</dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">App ID</dt>
                    <dd>{reverbAppID || 'missing'}</dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">App key</dt>
                    <dd>{reverbKeyConfigured ? 'configured' : 'missing'}</dd>
                </div>
            </dl>

            <p className="mb-4 rounded-md border border-sky-200 bg-sky-50 px-3 py-2 text-sm text-sky-900">{status}</p>

            <Form action="/demos/reverb/pings" method="post" className="mb-6 space-y-3 rounded-md border border-zinc-200 bg-white p-4">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="message" className="block text-sm font-medium text-zinc-700">
                                Ping message
                            </label>
                            <input
                                id="message"
                                name="message"
                                defaultValue="Hello from Reverb"
                                className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-sm"
                            />
                            {errors.message ? <p className="mt-1 text-sm text-red-600">{errors.message}</p> : null}
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-zinc-900 px-3 py-1.5 text-sm text-white hover:bg-zinc-800 disabled:opacity-50"
                        >
                            Broadcast ping
                        </button>
                    </>
                )}
            </Form>

            <div>
                <h2 className="text-sm font-medium text-zinc-800">Received pings</h2>
                {pings.length === 0 ? (
                    <p className="mt-2 text-sm text-zinc-500">None yet — open a second tab to this page for a clearer demo.</p>
                ) : (
                    <ul className="mt-2 divide-y divide-zinc-200 rounded-md border border-zinc-200 bg-white">
                        {pings.map((ping, index) => (
                            <li key={`${ping.sent_at}-${index}`} className="px-4 py-3 text-sm">
                                <p className="font-medium text-zinc-900">{ping.message}</p>
                                <p className="text-xs text-zinc-500">{ping.sent_at}</p>
                            </li>
                        ))}
                    </ul>
                )}
            </div>

            <ol className="mt-6 list-decimal space-y-1 pl-5 text-sm text-zinc-600">
                <li>
                    Ensure <code className="rounded bg-zinc-200 px-1">BROADCAST_CONNECTION=reverb</code> and Reverb keys
                    in <code>.env</code>.
                </li>
                <li>
                    Run <code className="rounded bg-zinc-200 px-1">laravel reverb:start</code> beside{' '}
                    <code className="rounded bg-zinc-200 px-1">laravel dev</code> (queue worker required).
                </li>
                <li>Broadcast a ping — this tab (and any other open demo tab) should receive it live.</li>
            </ol>
        </AppLayout>
    );
}
