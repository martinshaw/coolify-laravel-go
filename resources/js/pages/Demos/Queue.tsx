import { Form } from '@inertiajs/react';
import { useEchoPublic } from '@laravel/echo-react';
import { useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface QueueRun {
    id: number;
    status: string;
    message: string;
    started_at: string | null;
    finished_at: string | null;
    created_at: string;
}

interface Props {
    queueConnection: string;
    runs: QueueRun[];
}

type QueueRunUpdatedPayload = {
    queue_run_id: number;
    status: string;
};

export default function Queue({ queueConnection, runs }: Props) {
    const [notice, setNotice] = useState<string | null>(null);

    useEchoPublic<QueueRunUpdatedPayload>('demo', '.queue_run.updated', (event) => {
        setNotice(`Live: queue run #${event.queue_run_id} is now ${event.status}`);
    });

    return (
        <AppLayout>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Queue worker demo</h1>
                <p className="mt-1 text-sm text-zinc-600">
                    Dispatch <code className="rounded bg-zinc-200 px-1">CompleteQueueRun</code>. With{' '}
                    <code className="rounded bg-zinc-200 px-1">laravel dev</code> the worker should advance status after
                    ~2 seconds.
                </p>
            </div>

            <p className="mb-4 text-sm text-zinc-600">
                QUEUE_CONNECTION: <span className="font-medium text-zinc-900">{queueConnection}</span>
            </p>

            {notice ? (
                <p className="mb-4 rounded-md border border-sky-200 bg-sky-50 px-3 py-2 text-sm text-sky-900">{notice}</p>
            ) : null}

            <Form action="/demos/queue/runs" method="post" className="mb-6 space-y-3 rounded-md border border-zinc-200 bg-white p-4">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="message" className="block text-sm font-medium text-zinc-700">
                                Job message
                            </label>
                            <input
                                id="message"
                                name="message"
                                defaultValue="Process me on the queue"
                                className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-sm"
                            />
                            {errors.message ? <p className="mt-1 text-sm text-red-600">{errors.message}</p> : null}
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-zinc-900 px-3 py-1.5 text-sm text-white hover:bg-zinc-800 disabled:opacity-50"
                        >
                            Dispatch queue run
                        </button>
                    </>
                )}
            </Form>

            {runs.length === 0 ? (
                <p className="text-sm text-zinc-500">No runs yet.</p>
            ) : (
                <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 bg-white">
                    {runs.map((run) => (
                        <li key={run.id} className="flex items-start justify-between gap-4 px-4 py-3 text-sm">
                            <div>
                                <p className="font-medium text-zinc-900">
                                    #{run.id} — {run.message}
                                </p>
                                <p className="text-xs text-zinc-500">
                                    started {run.started_at ?? '—'} · finished {run.finished_at ?? '—'}
                                </p>
                            </div>
                            <span
                                className={
                                    run.status === 'completed'
                                        ? 'rounded-full bg-emerald-100 px-2 py-0.5 text-xs text-emerald-800'
                                        : run.status === 'running'
                                          ? 'rounded-full bg-amber-100 px-2 py-0.5 text-xs text-amber-800'
                                          : 'rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-700'
                                }
                            >
                                {run.status}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
