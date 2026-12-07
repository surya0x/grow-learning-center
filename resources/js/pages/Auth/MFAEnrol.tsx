import { useState } from 'react';
import { usePage } from '@inertiajs/react';

interface PageProps {
    csrfToken: string;
    [key: string]: unknown;
}

export default function MFAEnrol() {
    const { csrfToken } = usePage<PageProps>().props;
    const [secret, setSecret] = useState('');
    const [uri, setUri] = useState('');
    const [code, setCode] = useState('');
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);

    async function enrol() {
        setBusy(true);
        const res = await fetch('/mfa/enrol', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrfToken },
            body: JSON.stringify({}),
        });
        const data = await res.json().catch(() => ({}));
        setBusy(false);
        if (res.ok) {
            setSecret(data.secret ?? '');
            setUri(data.otpauth_uri ?? '');
        }
    }

    async function confirm(e: React.FormEvent) {
        e.preventDefault();
        setBusy(true);
        setError('');
        const res = await fetch('/mfa/enrol/verify', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrfToken },
            body: JSON.stringify({ code }),
        });
        const data = await res.json().catch(() => ({}));
        setBusy(false);
        if (!res.ok) {
            setError('Kode salah. Coba lagi.');
            return;
        }
        window.location.href = data.redirect ?? '/dashboard';
    }

    return (
        <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 font-sans text-[#0F172A]">
            <div className="w-full max-w-md rounded-lg border border-[#E5E7EB] bg-white p-6 shadow-sm">
                <h1 className="text-xl font-bold">Aktifkan 2FA (TOTP)</h1>
                <p className="mt-1 text-sm text-slate-500">Pindai atau salin secret ke aplikasi authenticator (Google Authenticator / Authy).</p>
                {!secret ? (
                    <button onClick={enrol} disabled={busy} className="mt-6 w-full rounded-lg bg-[#2563EB] px-3 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50">
                        {busy ? 'Membuat secret…' : 'Buat Secret TOTP'}
                    </button>
                ) : (
                    <div className="mt-6 space-y-4">
                        <div className="rounded-lg border border-[#E5E7EB] bg-[#F8FAFC] p-3">
                            <p className="text-xs font-medium text-slate-500">SECRET (tampil sekali)</p>
                            <p className="mt-1 break-all font-mono text-sm">{secret}</p>
                        </div>
                        <div className="rounded-lg border border-[#E5E7EB] bg-[#F8FAFC] p-3">
                            <p className="text-xs font-medium text-slate-500">OTPAUTH URI</p>
                            <p className="mt-1 break-all font-mono text-xs">{uri}</p>
                        </div>
                        <form onSubmit={confirm} className="space-y-4">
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
                                Aktifkan 2FA
                            </button>
                        </form>
                    </div>
                )}
            </div>
        </div>
    );
}
