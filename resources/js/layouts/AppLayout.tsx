import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { name, flash } = usePage().props as {
        name?: string;
        flash?: {
            toast?: string;
        };
    };

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-800">
            <header className="border-b border-zinc-200 bg-white">
                <div className="mx-auto flex max-w-3xl items-center justify-between gap-4 px-4 py-4">
                    <Link href="/" className="text-lg font-semibold tracking-tight text-zinc-900">
                        {name ?? 'Laravel for Go'}
                    </Link>
                    <nav className="flex flex-wrap items-center gap-4 text-sm">
                        <Link href="/" className="text-zinc-600 hover:text-zinc-900">
                            Welcome
                        </Link>
                        <Link href="/posts" className="text-zinc-600 hover:text-zinc-900">
                            Posts
                        </Link>
                        <Link href="/demos" className="text-zinc-600 hover:text-zinc-900">
                            Demos
                        </Link>
                        <Link
                            href="/posts/create"
                            className="rounded-md bg-zinc-900 px-3 py-1.5 text-white hover:bg-zinc-800"
                        >
                            New post
                        </Link>
                    </nav>
                </div>
            </header>

            {flash?.toast ? (
                <div className="border-b border-emerald-200 bg-emerald-50 px-4 py-2 text-center text-sm text-emerald-800">
                    {flash.toast}
                </div>
            ) : null}

            <main className="mx-auto max-w-3xl px-4 py-8">{children}</main>
        </div>
    );
}
