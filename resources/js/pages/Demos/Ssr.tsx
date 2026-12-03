import { useEffect, useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface Props {
    ssrEnabled: boolean;
    ssrURL: string;
    marker: string;
    renderedAt: string;
}

export default function Ssr({ ssrEnabled, ssrURL, marker, renderedAt }: Props) {
    const [hydratedAt, setHydratedAt] = useState<string | null>(null);
    const [markerInInitialHtml, setMarkerInInitialHtml] = useState<boolean | null>(null);

    useEffect(() => {
        setHydratedAt(new Date().toISOString());
        const present = document.documentElement.innerHTML.includes(marker);
        setMarkerInInitialHtml(present);
    }, [marker]);

    return (
        <AppLayout>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Inertia SSR demo</h1>
                <p className="mt-1 text-sm text-zinc-600">
                    This page ships a unique marker from Go. With SSR on, that marker appears in View Source before
                    JavaScript runs.
                </p>
            </div>

            <dl className="space-y-3 rounded-md border border-zinc-200 bg-white px-4 py-4 text-sm">
                <div>
                    <dt className="font-medium text-zinc-700">INERTIA_SSR</dt>
                    <dd className={ssrEnabled ? 'text-emerald-700' : 'text-amber-700'}>
                        {ssrEnabled ? 'enabled' : 'disabled (CSR only)'}
                    </dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">SSR URL</dt>
                    <dd className="font-mono text-xs text-zinc-600">{ssrURL}</dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">Server renderedAt</dt>
                    <dd className="font-mono text-xs text-zinc-600">{renderedAt}</dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">Client hydratedAt</dt>
                    <dd className="font-mono text-xs text-zinc-600">{hydratedAt ?? 'hydrating…'}</dd>
                </div>
                <div>
                    <dt className="font-medium text-zinc-700">Marker in document HTML</dt>
                    <dd>
                        {markerInInitialHtml === null
                            ? 'checking…'
                            : markerInInitialHtml
                              ? 'yes — present after load (expected with SSR or Inertia JSON in page)'
                              : 'no — unexpected'}
                    </dd>
                </div>
            </dl>

            <p
                id="ssr-demo-marker"
                data-ssr-marker={marker}
                className="mt-4 rounded-md border border-dashed border-zinc-300 bg-zinc-100 px-3 py-2 font-mono text-xs text-zinc-800"
            >
                {marker}
            </p>

            <div className="mt-6 space-y-2 text-sm text-zinc-600">
                <p className="font-medium text-zinc-800">How to verify</p>
                <ol className="list-decimal space-y-1 pl-5">
                    <li>
                        Set <code className="rounded bg-zinc-200 px-1">INERTIA_SSR=true</code> in <code>.env</code>.
                    </li>
                    <li>
                        Run <code className="rounded bg-zinc-200 px-1">npm run build:ssr</code> then{' '}
                        <code className="rounded bg-zinc-200 px-1">npm run ssr</code>.
                    </li>
                    <li>
                        Hard-refresh this page and View Source — search for the marker above inside the HTML body (not
                        only the JSON payload).
                    </li>
                </ol>
            </div>
        </AppLayout>
    );
}
