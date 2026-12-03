import { Link } from '@inertiajs/react';

import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';

const demos = [
    {
        href: '/demos/ssr',
        kicker: '01',
        title: 'Inertia SSR',
        body: 'See whether server-side rendering is enabled and prove HTML was rendered before hydration.',
    },
    {
        href: '/demos/reverb',
        kicker: '02',
        title: 'Reverb / WebSockets',
        body: 'Broadcast a ping over a public channel and watch Echo receive it in real time.',
    },
    {
        href: '/demos/queue',
        kicker: '03',
        title: 'Queue workers',
        body: 'Dispatch a job and watch status move from pending → running → completed.',
    },
];

export default function Index() {
    return (
        <AppLayout>
            <PageHeader
                title="Stack demos"
                description="Dedicated pages for validating SSR, Reverb, and queue workers — handy when proving a Coolify template."
            />

            <ul className="panel divide-y divide-[var(--color-line)] overflow-hidden">
                {demos.map((demo) => (
                    <li key={demo.href}>
                        <Link href={demo.href} className="demo-link">
                            <div className="flex items-baseline gap-3">
                                <span className="font-mono text-xs text-[var(--color-accent)]">{demo.kicker}</span>
                                <span className="font-serif text-xl tracking-tight text-[var(--color-ink)]">{demo.title}</span>
                            </div>
                            <p className="mt-1 pl-8 text-sm text-[var(--color-muted)]">{demo.body}</p>
                        </Link>
                    </li>
                ))}
            </ul>
        </AppLayout>
    );
}
