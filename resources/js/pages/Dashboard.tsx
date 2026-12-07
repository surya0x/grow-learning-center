import { useMemo, useState } from 'react';
import { usePage } from '@inertiajs/react';

interface AuthUser {
    public_id: string;
    name: string;
    email: string;
    role: string;
}

interface PageProps {
    auth?: { user: AuthUser };
    stats?: { users: number; classes: number; packages: number; unpaid: number };
    classes?: { public_id: string; name: string }[];
    packages?: { public_id: string; title: string }[];
    sessions?: { title: string; score: number | null; status: string }[];
    children?: { public_id: string; name: string }[];
    invoices?: { public_id: string; amount: number; status: string }[];
    csrfToken?: string;
    [key: string]: unknown;
}

const NAV = [
    { label: 'Dashboard', href: '/dashboard' },
    { label: 'Tryout / CBT', href: '/cbt' },
    { label: 'Audit Log (Admin)', href: '/admin/audit-logs' },
    { label: 'Tagihan SPP', href: '/billing/invoices' },
];

export default function Dashboard() {
    const props = usePage<PageProps>().props;
    const user = props.auth?.user;
    const [palette, setPalette] = useState(false);
    const [query, setQuery] = useState('');
    const filtered = useMemo(
        () => NAV.filter((n) => n.label.toLowerCase().includes(query.toLowerCase())),
        [query],
    );

    return (
        <div className="min-h-screen bg-[#F8FAFC] font-sans text-[#0F172A]">
            <header className="flex items-center justify-between border-b border-[#E5E7EB] bg-white px-6 py-3">
                <div>
                    <h1 className="text-lg font-bold">Grow Learning Center</h1>
                    <p className="text-xs text-slate-500">
                        Halo, {user?.name ?? 'Pengguna'} · {user?.role ?? '-'}
                    </p>
                </div>
                <div className="flex items-center gap-2">
                    <button
                        onClick={() => setPalette(true)}
                        className="rounded-lg border border-[#E5E7EB] px-3 py-1.5 text-sm text-slate-600 hover:bg-gray-50"
                    >
                        Cari… <span className="text-xs text-slate-400">Ctrl+K</span>
                    </button>
                    <button
                        onClick={async () => {
                            const token = (props as PageProps).csrfToken as string | undefined;
                            await fetch('/logout', {
                                method: 'POST',
                                headers: { Accept: 'application/json', 'X-CSRF-TOKEN': token ?? '' },
                            });
                            window.location.href = '/login';
                        }}
                        className="rounded-lg border border-[#E5E7EB] px-3 py-1.5 text-sm text-slate-600 hover:bg-gray-50"
                    >
                        Keluar
                    </button>
                </div>
            </header>

            {palette && (
                <div className="fixed inset-0 z-10 flex items-start justify-center bg-black/30 pt-24" onClick={() => setPalette(false)}>
                    <div className="w-full max-w-md rounded-lg border border-[#E5E7EB] bg-white p-4 shadow-lg" onClick={(e) => e.stopPropagation()}>
                        <input
                            autoFocus
                            value={query}
                            onChange={(e) => setQuery(e.target.value)}
                            placeholder="Ketik untuk mencari halaman…"
                            className="w-full rounded-lg border border-[#E5E7EB] px-3 py-2 text-sm outline-none focus:border-[#2563EB]"
                        />
                        <ul className="mt-2">
                            {filtered.map((n) => (
                                <li key={n.href}>
                                    <a href={n.href} className="block rounded-md px-3 py-2 text-sm hover:bg-gray-50">
                                        {n.label}
                                    </a>
                                </li>
                            ))}
                            {filtered.length === 0 && <li className="px-3 py-2 text-sm text-slate-400">Tidak ada hasil.</li>}
                        </ul>
                    </div>
                </div>
            )}

            <main className="mx-auto max-w-4xl px-6 py-8">
                {props.stats && (
                    <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
                        {[
                            ['Pengguna', props.stats.users],
                            ['Kelas', props.stats.classes],
                            ['Paket Tryout', props.stats.packages],
                            ['Tagihan Belum Lunas', props.stats.unpaid],
                        ].map(([label, value]) => (
                            <div key={label as string} className="rounded-lg border border-[#E5E7EB] bg-white p-4">
                                <p className="text-xs text-slate-500">{label}</p>
                                <p className="mt-1 text-2xl font-bold">{value}</p>
                            </div>
                        ))}
                    </div>
                )}

                {props.classes && (
                    <section className="mt-6 rounded-lg border border-[#E5E7EB] bg-white p-4">
                        <h2 className="font-semibold">Kelas yang Anda Ampu</h2>
                        <ul className="mt-2 space-y-1 text-sm">
                            {props.classes.map((c) => (
                                <li key={c.public_id} className="rounded-md border border-[#E5E7EB] px-3 py-2">{c.name}</li>
                            ))}
                            {props.classes.length === 0 && <li className="text-slate-400">Belum ada kelas.</li>}
                        </ul>
                    </section>
                )}

                {props.packages && (
                    <section className="mt-6 rounded-lg border border-[#E5E7EB] bg-white p-4">
                        <h2 className="font-semibold">Paket Tryout</h2>
                        <ul className="mt-2 space-y-1 text-sm">
                            {props.packages.map((p) => (
                                <li key={p.public_id} className="flex items-center justify-between rounded-md border border-[#E5E7EB] px-3 py-2">
                                    <span>{p.title}</span>
                                    <a href={`/cbt/${p.public_id}`} className="rounded-md bg-[#2563EB] px-3 py-1 text-xs font-medium text-white">
                                        Mulai
                                    </a>
                                </li>
                            ))}
                        </ul>
                    </section>
                )}

                {props.sessions && props.sessions.length > 0 && (
                    <section className="mt-6 rounded-lg border border-[#E5E7EB] bg-white p-4">
                        <h2 className="font-semibold">Riwayat Ujian</h2>
                        <ul className="mt-2 space-y-1 text-sm">
                            {props.sessions.map((s, i) => (
                                <li key={i} className="flex justify-between rounded-md border border-[#E5E7EB] px-3 py-2">
                                    <span>{s.title}</span>
                                    <span className="font-medium">{s.score ?? '—'} · {s.status}</span>
                                </li>
                            ))}
                        </ul>
                    </section>
                )}

                {props.children && (
                    <section className="mt-6 rounded-lg border border-[#E5E7EB] bg-white p-4">
                        <h2 className="font-semibold">Anak Anda</h2>
                        <ul className="mt-2 space-y-1 text-sm">
                            {props.children.map((c) => (
                                <li key={c.public_id} className="flex items-center justify-between rounded-md border border-[#E5E7EB] px-3 py-2">
                                    <span>{c.name}</span>
                                    <a href={`/reports/${c.public_id}`} className="text-[#2563EB]">Lihat Rapor →</a>
                                </li>
                            ))}
                            {props.children.length === 0 && <li className="text-slate-400">Belum ada anak tertaut.</li>}
                        </ul>
                    </section>
                )}

                {props.invoices && (
                    <section className="mt-6 rounded-lg border border-[#E5E7EB] bg-white p-4">
                        <h2 className="font-semibold">Tagihan SPP</h2>
                        <ul className="mt-2 space-y-1 text-sm">
                            {props.invoices.map((inv) => (
                                <li key={inv.public_id} className="flex justify-between rounded-md border border-[#E5E7EB] px-3 py-2">
                                    <span>Rp {inv.amount.toLocaleString('id-ID')}</span>
                                    <span className={inv.status === 'PAID' ? 'text-[#059669]' : 'text-[#D97706]'}>{inv.status}</span>
                                </li>
                            ))}
                            {props.invoices.length === 0 && <li className="text-slate-400">Tidak ada tagihan.</li>}
                        </ul>
                    </section>
                )}
            </main>
        </div>
    );
}
