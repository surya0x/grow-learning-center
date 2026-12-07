import { useState } from 'react';
import { usePage } from '@inertiajs/react';

interface PageProps {
    csrfToken: string;
    [key: string]: unknown;
}

export default function Login() {
    const { csrfToken } = usePage<PageProps>().props;
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);

    async function submit(e: React.FormEvent) {
        e.preventDefault();
        setBusy(true);
        setError('');
        const res = await fetch('/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrfToken },
            body: JSON.stringify({ email, password }),
        });
        const data = await res.json().catch(() => ({}));
        setBusy(false);
        if (!res.ok) {
            setError(data.error === 'invalid_credentials' ? 'Email atau password salah.' : 'Login gagal. Coba lagi.');
            return;
        }
        window.location.href = data.redirect ?? '/dashboard';
    }

    return (
        <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 font-sans text-[#0F172A]">
            <div className="w-full max-w-sm rounded-lg border border-[#E5E7EB] bg-white p-6 shadow-sm">
                <h1 className="text-xl font-bold">Grow Learning Center</h1>
                <p className="mt-1 text-sm text-slate-500">Masuk ke akun belajar Anda.</p>
                <form onSubmit={submit} className="mt-6 space-y-4">
                    <div>
                        <label className="text-sm font-medium">Email</label>
                        <input
                            type="email"
                            required
                            value={email}
                            onChange={(e) => setEmail(e.target.value)}
                            className="mt-1 w-full rounded-lg border border-[#E5E7EB] px-3 py-2 text-sm outline-none focus:border-[#2563EB]"
                            placeholder="nama@grow.local"
                        />
                    </div>
                    <div>
                        <label className="text-sm font-medium">Password</label>
                        <input
                            type="password"
                            required
                            value={password}
                            onChange={(e) => setPassword(e.target.value)}
                            className="mt-1 w-full rounded-lg border border-[#E5E7EB] px-3 py-2 text-sm outline-none focus:border-[#2563EB]"
                            placeholder="••••••••"
                        />
                    </div>
                    {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-[#DC2626]">{error}</p>}
                    <button
                        type="submit"
                        disabled={busy}
                        className="w-full rounded-lg bg-[#2563EB] px-3 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                    >
                        {busy ? 'Memeriksa…' : 'Masuk'}
                    </button>
                </form>
                <p className="mt-4 text-center text-xs text-slate-400">Admin &amp; pengajar wajib verifikasi TOTP setelah login.</p>
            </div>
        </div>
    );
}
