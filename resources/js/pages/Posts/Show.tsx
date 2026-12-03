import { Form, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

interface Post {
    id: number;
    title: string;
    body: string;
    processed_at: string | null;
    created_at: string;
    updated_at: string;
}

interface Props {
    post: Post;
}

export default function Show({ post }: Props) {
    return (
        <AppLayout>
            <div className="mb-6 flex items-start justify-between gap-4">
                <div>
                    <p className="text-sm text-zinc-500">
                        <Link href="/posts" className="hover:underline">
                            Posts
                        </Link>
                        <span className="mx-2">/</span>
                        #{post.id}
                    </p>
                    <h1 className="mt-1 text-2xl font-semibold tracking-tight text-zinc-900">{post.title}</h1>
                </div>
                <div className="flex items-center gap-3 text-sm">
                    <Link href={`/posts/${post.id}/edit`} className="text-zinc-600 hover:text-zinc-900">
                        Edit
                    </Link>
                    <Form action={`/posts/${post.id}`} method="delete">
                        {({ processing }) => (
                            <button type="submit" disabled={processing} className="text-red-700 hover:underline">
                                Delete
                            </button>
                        )}
                    </Form>
                </div>
            </div>

            <article className="rounded-md border border-zinc-200 bg-white px-4 py-5">
                <p className="whitespace-pre-wrap text-zinc-700">{post.body}</p>
                <dl className="mt-6 grid gap-2 text-xs text-zinc-500 sm:grid-cols-2">
                    <div>
                        <dt className="font-medium text-zinc-700">Processed at</dt>
                        <dd>{post.processed_at ?? 'Waiting for queue worker…'}</dd>
                    </div>
                    <div>
                        <dt className="font-medium text-zinc-700">Updated</dt>
                        <dd>{post.updated_at}</dd>
                    </div>
                </dl>
            </article>
        </AppLayout>
    );
}
