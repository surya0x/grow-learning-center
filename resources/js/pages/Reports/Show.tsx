import { usePage } from '@inertiajs/react';

interface Session {
    public_id: string;
    title: string;
    status: string;
    score: number | null;
    started_at: string;
}

interface PageProps {
    student?: { public_id: string; name: string };
    sessions?: Session[];
    [key: string]: unknown;
}

function barColor(pct: number) {
    if (pct >= 70) return '#059669';
    if (pct >= 40) return '#D97706';
    return '#DC2626';
}

export default function ReportShow() {
    const { student, sessions } = usePage<PageProps>().props;
    const list = sessions ?? [];
    const submitted = list.filter((s) => s.score !== null);
    const avg = submitted.length > 0 ? Math.round(submitted.reduce((a, s) => a + (s.score ?? 0), 0) / submitted.length) : 0;

    return (
        <div className="min-h-screen bg-[#F8FAFC] font-sans text-[#0F172A]">
            <header className="border-b border-[#E5E7EB] bg-white px-6 py-3">
                <h1 className="text-lg font-bold">Rapor — {student?.name ?? ''}</h1>
                <p className="text-xs text-slate-500">Perkembangan hasil tryout.</p>
            </header>
            <main className="mx-auto max-w-2xl px-6 py-8">
                <div className="rounded-lg border border-[#E5E7EB] bg-white p-4">
                    <p className="text-sm text-slate-500">Rata-rata skor (dari {submitted.length} ujian selesai)</p>
                    <div className="mt-2 h-3 w-full overflow-hidden rounded-full bg-gray-100">
                        <div className="h-full rounded-full" style={{ width: `${avg * 20}%`, backgroundColor: barColor(avg * 20) }} />
                    </div>
                    <p className="mt-2 text-2xl font-bold">{submitted.length > 0 ? `${avg} / 5` : '—'}</p>
                </div>
                <ul className="mt-6 space-y-3">
                    {list.map((s) => {
                        const pct = s.score !== null ? (s.score / 5) * 100 : 0;
                        return (
                            <li key={s.public_id} className="rounded-lg border border-[#E5E7EB] bg-white p-4">
                                <div className="flex justify-between text-sm">
                                    <span className="font-medium">{s.title}</span>
                                    <span>{s.score !== null ? `${s.score} / 5` : s.status}</span>
                                </div>
                                <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-gray-100">
                                    <div className="h-full rounded-full" style={{ width: `${pct}%`, backgroundColor: barColor(pct) }} />
                                </div>
                                <p className="mt-1 text-xs text-slate-400">{s.started_at}</p>
                            </li>
                        );
                    })}
                    {list.length === 0 && <li className="text-sm text-slate-400">Belum ada ujian.</li>}
                </ul>
                <a href="/dashboard" className="mt-6 inline-block text-sm text-[#2563EB]">← Kembali ke Dashboard</a>
            </main>
        </div>
    );
}
