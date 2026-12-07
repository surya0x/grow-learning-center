import { usePage } from '@inertiajs/react';

interface PageProps {
    packages?: { public_id: string; title: string; duration_seconds: number }[];
    [key: string]: unknown;
}

export default function CBTList() {
    const { packages } = usePage<PageProps>().props;
    return (
        <div className="min-h-screen bg-[#F8FAFC] font-sans text-[#0F172A]">
            <header className="border-b border-[#E5E7EB] bg-white px-6 py-3">
                <h1 className="text-lg font-bold">Tryout / CBT</h1>
                <p className="text-xs text-slate-500">Pilih paket tryout untuk memulai ujian berwaktu.</p>
            </header>
            <main className="mx-auto max-w-2xl px-6 py-8">
                <ul className="space-y-3">
                    {(packages ?? []).map((p) => (
                        <li key={p.public_id} className="flex items-center justify-between rounded-lg border border-[#E5E7EB] bg-white px-4 py-3">
                            <div>
                                <p className="font-medium">{p.title}</p>
                                <p className="text-xs text-slate-500">Durasi {Math.round(p.duration_seconds / 60)} menit</p>
                            </div>
                            <a href={`/cbt/${p.public_id}`} className="rounded-lg bg-[#2563EB] px-3 py-1.5 text-sm font-medium text-white">
                                Mulai
                            </a>
                        </li>
                    ))}
                    {(packages ?? []).length === 0 && <li className="text-sm text-slate-400">Belum ada paket tryout.</li>}
                </ul>
                <a href="/dashboard" className="mt-6 inline-block text-sm text-[#2563EB]">← Kembali ke Dashboard</a>
            </main>
        </div>
    );
}
