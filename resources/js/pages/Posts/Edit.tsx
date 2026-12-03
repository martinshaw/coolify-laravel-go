import { Form, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

interface Post {
    id: number;
    title: string;
    body: string;
}

interface Props {
    post: Post;
}

export default function Edit({ post }: Props) {
    return (
        <AppLayout>
            <div className="mb-6">
                <p className="text-sm text-zinc-500">
                    <Link href={`/posts/${post.id}`} className="hover:underline">
                        Post #{post.id}
                    </Link>
                    <span className="mx-2">/</span>
                    Edit
                </p>
                <h1 className="mt-1 text-2xl font-semibold tracking-tight text-zinc-900">Edit post</h1>
            </div>

            <Form
                action={`/posts/${post.id}`}
                method="put"
                className="space-y-4 rounded-md border border-zinc-200 bg-white p-4"
            >
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="title" className="block text-sm font-medium text-zinc-700">
                                Title
                            </label>
                            <input
                                id="title"
                                name="title"
                                defaultValue={post.title}
                                className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-sm"
                            />
                            {errors.title ? <p className="mt-1 text-sm text-red-600">{errors.title}</p> : null}
                        </div>
                        <div>
                            <label htmlFor="body" className="block text-sm font-medium text-zinc-700">
                                Body
                            </label>
                            <textarea
                                id="body"
                                name="body"
                                rows={6}
                                defaultValue={post.body}
                                className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-sm"
                            />
                            {errors.body ? <p className="mt-1 text-sm text-red-600">{errors.body}</p> : null}
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-zinc-900 px-3 py-1.5 text-sm text-white hover:bg-zinc-800 disabled:opacity-50"
                        >
                            Save changes
                        </button>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
