import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

const demos = [
    {
        href: '/demos/ssr',
        title: 'Inertia SSR',
        body: 'See whether server-side rendering is enabled and prove HTML was rendered before hydration.',
    },
    {
        href: '/demos/reverb',
        title: 'Reverb / WebSockets',
        body: 'Broadcast a ping over a public channel and watch Echo receive it in real time.',
    },
    {
        href: '/demos/queue',
        title: 'Queue workers',
        body: 'Dispatch a job and watch status move from pending → running → completed.',
    },
];

export default function Index() {
    return (
        <AppLayout>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Stack demos</h1>
                <p className="mt-1 text-sm text-zinc-600">
                    Dedicated pages for validating SSR, Reverb, and queue workers (useful for Coolify templates).
                </p>
            </div>

            <ul className="space-y-3">
                {demos.map((demo) => (
                    <li key={demo.href} className="rounded-md border border-zinc-200 bg-white px-4 py-4">
                        <Link href={demo.href} className="text-lg font-medium text-zinc-900 hover:underline">
                            {demo.title}
                        </Link>
                        <p className="mt-1 text-sm text-zinc-600">{demo.body}</p>
                    </li>
                ))}
            </ul>
        </AppLayout>
    );
}
