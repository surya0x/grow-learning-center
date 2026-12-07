import { useEffect, useRef, useState } from 'react';
import { usePage } from '@inertiajs/react';

interface PageProps {
    packagePublicId: string;
    csrfToken: string;
    [key: string]: unknown;
}

interface Question {
    public_id: string;
    stem: string;
    options: { key: string; text: string }[];
}

export default function Exam() {
    const { packagePublicId, csrfToken } = usePage<PageProps>().props;
    const [sessionId, setSessionId] = useState('');
    const [questions, setQuestions] = useState<Question[]>([]);
    const [answers, setAnswers] = useState<Record<string, string>>({});
    const [expiresAt, setExpiresAt] = useState('');
    const [remaining, setRemaining] = useState(0);
    const [saved, setSaved] = useState('');
    const [result, setResult] = useState<{ score: number; total: number } | null>(null);
    const [error, setError] = useState('');
    const startedRef = useRef(false);

    const headers = { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrfToken };

    useEffect(() => {
        if (startedRef.current) return;
        startedRef.current = true;
        fetch('/cbt/start', { method: 'POST', headers, body: JSON.stringify({ package_public_id: packagePublicId }) })
            .then(async (res) => {
                const data = await res.json();
                if (!res.ok) {
                    setError(data.error ?? 'Gagal memulai ujian.');
                    return;
                }
                setSessionId(data.session_public_id);
                setQuestions(data.questions ?? []);
                setExpiresAt(data.expires_at);
            })
            .catch(() => setError('Gagal memulai ujian.'));
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(() => {
        if (!expiresAt) return;
        const t = setInterval(() => {
            const left = Math.max(0, Math.floor((new Date(expiresAt).getTime() - Date.now()) / 1000));
            setRemaining(left);
            if (left === 0) clearInterval(t);
        }, 1000);
        return () => clearInterval(t);
    }, [expiresAt]);

    useEffect(() => {
        if (!sessionId) return;
        const onVis = () => {
            if (document.hidden) {
                fetch(`/cbt/${sessionId}/telemetry`, { method: 'POST', headers, body: JSON.stringify({ event: 'tab_switch' }) }).catch(() => undefined);
            }
        };
        document.addEventListener('visibilitychange', onVis);
        return () => document.removeEventListener('visibilitychange', onVis);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [sessionId]);

    async function choose(qid: string, key: string) {
        const next = { ...answers, [qid]: key };
        setAnswers(next);
        const res = await fetch(`/cbt/${sessionId}/answers`, {
            method: 'PATCH',
            headers,
            body: JSON.stringify({ answers: { [qid]: key } }),
        });
        if (res.ok) setSaved('Tersimpan aman');
        else setSaved('Gagal menyimpan — waktu habis?');
    }

    async function submit() {
        const res = await fetch(`/cbt/${sessionId}/submit`, { method: 'POST', headers, body: JSON.stringify({}) });
        const data = await res.json().catch(() => ({}));
        if (res.ok) setResult({ score: data.score, total: data.total });
        else setError(data.error ?? 'Gagal submit.');
    }

    const mm = String(Math.floor(remaining / 60)).padStart(2, '0');
    const ss = String(remaining % 60).padStart(2, '0');

    if (result) {
        return (
            <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] font-sans text-[#0F172A]">
                <div className="w-full max-w-sm rounded-lg border border-[#E5E7EB] bg-white p-6 text-center shadow-sm">
                    <h1 className="text-xl font-bold">Ujian Selesai</h1>
                    <p className="mt-2 text-4xl font-bold text-[#2563EB]">
                        {result.score} / {result.total}
                    </p>
                    <p className="mt-1 text-sm text-slate-500">Skor Anda (benar dari total soal).</p>
                    <a href="/dashboard" className="mt-6 inline-block rounded-lg bg-[#2563EB] px-4 py-2 text-sm font-medium text-white">
                        Kembali ke Dashboard
                    </a>
                </div>
            </div>
        );
    }

    return (
        <div
            className="min-h-screen bg-white font-sans text-[#0F172A]"
            onContextMenu={(e) => e.preventDefault()}
            onCopy={(e) => e.preventDefault()}
        >
            <header className="sticky top-0 flex items-center justify-between border-b border-[#E5E7EB] bg-white px-6 py-3">
                <h1 className="text-base font-bold">Tryout CBT</h1>
                <div className="flex items-center gap-3">
                    {saved && <span className="text-xs text-[#059669]">{saved}</span>}
                    <span className="rounded-lg border border-[#E5E7EB] px-3 py-1 font-mono text-sm">
                        {mm}:{ss}
                    </span>
                </div>
            </header>
            <main className="mx-auto max-w-2xl px-6 py-8">
                {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-[#DC2626]">{error}</p>}
                {questions.map((q, i) => (
                    <div key={q.public_id} className="mb-6 rounded-lg border border-[#E5E7EB] p-4">
                        <p className="font-medium">
                            {i + 1}. {q.stem}
                        </p>
                        <div className="mt-3 space-y-2">
                            {q.options.map((o) => (
                                <button
                                    key={o.key}
                                    onClick={() => choose(q.public_id, o.key)}
                                    className={`flex w-full items-center gap-3 rounded-lg border px-3 py-2 text-left text-sm ${
                                        answers[q.public_id] === o.key
                                            ? 'border-[#2563EB] bg-blue-50'
                                            : 'border-[#E5E7EB] hover:bg-gray-50'
                                    }`}
                                >
                                    <span className="flex h-6 w-6 items-center justify-center rounded-full border border-[#E5E7EB] text-xs font-bold">
                                        {o.key}
                                    </span>
                                    <span>{o.text}</span>
                                </button>
                            ))}
                        </div>
                    </div>
                ))}
                {questions.length > 0 && (
                    <button onClick={submit} className="w-full rounded-lg bg-[#2563EB] px-3 py-2 text-sm font-medium text-white hover:bg-blue-700">
                        Kumpulkan Jawaban
                    </button>
                )}
                <p className="mt-4 text-center text-xs text-slate-400">Klik kanan dan copy soal dinonaktifkan selama ujian.</p>
            </main>
        </div>
    );
}
