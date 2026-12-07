import { useState } from 'react';
import { usePage } from '@inertiajs/react';

interface PageProps {
    csrfToken: string;
    [key: string]: unknown;
}

function useTotpSubmit(url: string) {
    const { csrfToken } = usePage<PageProps>().props;
    const [code, setCode] = useState('');
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);

    async function submit(e: React.FormEvent) {
        e.preventDefault();
        setBusy(true);
        setError('');
        const res = await fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrfToken },
            body: JSON.stringify({ code }),
        });
        const data = await res.json().catch(() => ({}));
        setBusy(false);
        if (!res.ok) {
            setError('Kode salah. Periksa aplikasi authenticator Anda.');
            return;
        }
        window.location.href = data.redirect ?? '/dashboard';
    }
    return { code, setCode, error, busy, submit };
}

function Card({ title, subtitle, children }: { title: string; subtitle: string; children: React.ReactNode }) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 font-sans text-[#0F172A]">
            <div className="w-full max-w-sm rounded-lg border border-[#E5E7EB] bg-white p-6 shadow-sm">
                <h1 className="text-xl font-bold">{title}</h1>
                <p className="mt-1 text-sm text-slate-500">{subtitle}</p>
                {children}
            </div>
        </div>
    );
}

export function MFA() {
    const { code, setCode, error, busy, submit } = useTotpSubmit('/mfa/verify');
    return (
        <Card title="Verifikasi 2FA" subtitle="Masukkan kode 6 digit dari aplikasi authenticator Anda.">
            <form onSubmit={submit} className="mt-6 space-y-4">
                <input
                    inputMode="numeric"
                    required
                    maxLength={6}
                    value={code}
                    onChange={(e) => setCode(e.target.value.replace(/\D/g, ''))}
                    className="w-full rounded-lg border border-[#E5E7EB] px-3 py-2 text-center text-lg tracking-[0.5em] outline-none focus:border-[#2563EB]"
                    placeholder="000000"
                />
                {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-[#DC2626]">{error}</p>}
                <button type="submit" disabled={busy} className="w-full rounded-lg bg-[#2563EB] px-3 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50">
                    {busy ? 'Memeriksa…' : 'Verifikasi'}
                </button>
                <a href="/mfa/enrol" className="block text-center text-sm text-[#2563EB]">Belum enrol? Aktifkan TOTP</a>
            </form>
        </Card>
    );
}

export default MFA;
