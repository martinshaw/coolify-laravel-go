import { Link, usePage } from '@inertiajs/react';
import { useEchoPublic } from '@laravel/echo-react';
import { useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface Post {
    id: number;
    title: string;
    body: string;
    processed_at: string | null;
    created_at: string;
}

interface Props {
    posts: Post[];
}

type PostCreatedPayload = {
    post_id: number;
    title: string;
};

export default function Index({ posts }: Props) {
    const [notice, setNotice] = useState<string | null>(null);
    const page = usePage();

    useEchoPublic<PostCreatedPayload>('posts', '.post.created', (event) => {
        setNotice(`Live: “${event.title}” was created (id ${event.post_id}).`);
    });

    useEchoPublic('posts', '.post.processed', () => {
        setNotice('Live: a post finished queue processing.');
    });

    return (
        <AppLayout>
            <div className="mb-6 flex items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Posts</h1>
                    <p className="mt-1 text-sm text-zinc-600">
                        CRUD demo with queues, events, and WebSocket broadcasts. Page props refresh via Inertia live
                        props when Reverb is running.
                    </p>
                </div>
                <Link
                    href="/posts/create"
                    className="rounded-md bg-zinc-900 px-3 py-1.5 text-sm text-white hover:bg-zinc-800"
                >
                    New post
                </Link>
            </div>

            {notice ? (
                <p className="mb-4 rounded-md border border-sky-200 bg-sky-50 px-3 py-2 text-sm text-sky-900">
                    {notice}
                </p>
            ) : null}

            {posts.length === 0 ? (
                <p className="text-sm text-zinc-600">No posts yet. Create one to exercise the stack.</p>
            ) : (
                <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 bg-white">
                    {posts.map((post) => (
                        <li key={post.id} className="flex items-center justify-between gap-4 px-4 py-3">
                            <div>
                                <Link href={`/posts/${post.id}`} className="font-medium text-zinc-900 hover:underline">
                                    {post.title}
                                </Link>
                                <p className="text-xs text-zinc-500">
                                    {post.processed_at ? 'Processed by queue' : 'Pending queue processing'}
                                </p>
                            </div>
                            <Link href={`/posts/${post.id}/edit`} className="text-sm text-zinc-600 hover:text-zinc-900">
                                Edit
                            </Link>
                        </li>
                    ))}
                </ul>
            )}

            <p className="mt-6 text-xs text-zinc-400">Inertia component: {String(page.component)}</p>
        </AppLayout>
    );
}
