import { Link } from '@inertiajs/react';

const FEATURES = [
    {
        title: 'Tryout & CBT Online',
        body: 'Ujian dengan timer dari server, soal dan pilihan jawaban diacak, jawaban tersimpan otomatis, dan nilai dihitung di server.',
        icon: (
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    d="M9 12h6M9 16h6M9 8h1M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8l-6-6Z"
                />
            </svg>
        ),
    },
    {
        title: 'Modul Belajar',
        body: 'Materi belajar per kelas, contohnya Matematika Dasar: Bilangan Bulat untuk Kelas 7A.',
        icon: (
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20V2H6.5A2.5 2.5 0 0 0 4 4.5v15ZM4 19.5A2.5 2.5 0 0 0 6.5 22H20v-5"
                />
            </svg>
        ),
    },
    {
        title: 'Laporan untuk Orang Tua',
        body: 'Orang tua terhubung ke akun anak lewat kode 8 digit dan bisa melihat laporan nilai anaknya sendiri. Capaian ditandai progress bar hijau, kuning, atau merah.',
        icon: (
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                <path strokeLinecap="round" strokeLinejoin="round" d="M3 3v18h18M8 16v-5M13 16V8M18 16v-8" />
            </svg>
        ),
    },
    {
        title: 'Absensi QR',
        body: 'Absensi dengan kode QR dinamis yang berganti setiap 15 detik.',
        icon: (
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                <rect x="3" y="3" width="7" height="7" rx="1" />
                <rect x="14" y="3" width="7" height="7" rx="1" />
                <rect x="3" y="14" width="7" height="7" rx="1" />
                <path strokeLinecap="round" d="M14 14h3v3h-3zM21 14v.01M14 21v.01M21 21v.01M18 18h.01" />
            </svg>
        ),
    },
    {
        title: 'Tagihan & Pembayaran',
        body: 'Invoice tercatat rapi dan status lunas atau belum lunas terpantau di dashboard.',
        icon: (
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                <rect x="2" y="5" width="20" height="14" rx="2" />
                <path strokeLinecap="round" d="M2 10h20M6 15h4" />
            </svg>
        ),
    },
    {
        title: 'Dashboard per Peran',
        body: 'Admin, guru, siswa, dan orang tua masing-masing punya dashboard sendiri; admin juga punya audit log dan Command Palette (Ctrl+K) untuk perintah cepat.',
        icon: (
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                <rect x="3" y="3" width="7" height="7" rx="1" />
                <rect x="14" y="3" width="7" height="7" rx="1" />
                <rect x="3" y="14" width="7" height="7" rx="1" />
                <rect x="14" y="14" width="7" height="7" rx="1" />
            </svg>
        ),
    },
];

const STEPS = [
    {
        n: '1',
        title: 'Masuk',
        body: 'Gunakan akun yang diberikan oleh lembaga.',
    },
    {
        n: '2',
        title: 'Pilih tryout atau modul',
        body: 'Contoh: Tryout Matematika Dasar, 5 soal, 60 menit.',
    },
    {
        n: '3',
        title: 'Kerjakan ujian',
        body: 'Timer berjalan dan jawaban tersimpan otomatis.',
    },
    {
        n: '4',
        title: 'Lihat hasil',
        body: 'Nilai langsung tampil; orang tua memantau lewat laporan anak.',
    },
];

const STATS = [
    { value: '4', label: 'Peran pengguna — siswa, orang tua, guru, admin' },
    { value: '5', label: 'Soal di Tryout Matematika Dasar' },
    { value: '60', label: 'Menit durasi tryout' },
    { value: '15 dtk', label: 'Rotasi kode QR absensi' },
];

export default function Landing() {
    return (
        <div className="min-h-screen bg-white font-sans text-[#0F172A] antialiased">
            <header className="sticky top-0 z-10 border-b border-[#E5E7EB] bg-white/90 backdrop-blur">
                <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
                    <span className="text-lg font-bold tracking-tight">Grow Learning Center</span>
                    <Link
                        href="/login"
                        className="rounded-lg bg-[#2563EB] px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-[#1D4ED8]"
                    >
                        Masuk
                    </Link>
                </div>
            </header>

            <main>
                {/* Hero */}
                <section className="bg-[#F8FAFC]">
                    <div className="mx-auto max-w-6xl px-6 pb-16 pt-20 text-center sm:pt-24">
                        <p className="inline-flex items-center rounded-full border border-[#E5E7EB] bg-white px-3 py-1 text-xs font-medium text-slate-500 shadow-sm">
                            Platform belajar &amp; manajemen bimbel
                        </p>
                        <h1 className="mx-auto mt-6 max-w-3xl text-5xl font-extrabold leading-[1.05] tracking-tight sm:text-6xl">
                            Belajar terarah, <span className="text-[#2563EB]">terpantau</span>, dan aman.
                        </h1>
                        <p className="mx-auto mt-6 max-w-xl text-lg leading-relaxed text-slate-500">
                            Grow Learning Center membantu siswa belajar lewat tryout online, modul, dan laporan nilai —
                            dengan guru dan orang tua yang selalu bisa memantau.
                        </p>
                        <div className="mt-9 flex flex-col items-center justify-center gap-3 sm:flex-row">
                            <Link
                                href="/login"
                                className="rounded-lg bg-[#2563EB] px-6 py-3 text-sm font-medium text-white shadow-md transition hover:bg-[#1D4ED8]"
                            >
                                Masuk ke Akun
                            </Link>
                            <a
                                href="#fitur"
                                className="rounded-lg border border-[#E5E7EB] bg-white px-6 py-3 text-sm font-medium shadow-sm transition hover:bg-slate-50"
                            >
                                Lihat Fitur
                            </a>
                        </div>
                        <p className="mt-5 text-xs text-slate-400">
                            Untuk siswa &middot; orang tua &middot; guru &middot; admin
                        </p>

                        {/* Product mockup: student workspace, Flint-style */}
                        <div className="mx-auto mt-14 max-w-4xl overflow-hidden rounded-lg border border-[#E5E7EB] bg-white text-left shadow-xl shadow-slate-200">
                            <div className="flex items-center gap-2 border-b border-[#E5E7EB] bg-[#F8FAFC] px-4 py-2.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-[#FCA5A5]" />
                                <span className="h-2.5 w-2.5 rounded-full bg-[#FCD34D]" />
                                <span className="h-2.5 w-2.5 rounded-full bg-[#86EFAC]" />
                                <span className="ml-3 flex-1 truncate rounded-md bg-white px-3 py-1 text-xs text-slate-400 ring-1 ring-[#E5E7EB]">
                                    grow-learning-center / dashboard
                                </span>
                            </div>
                            <div className="flex">
                                <div className="hidden w-44 shrink-0 flex-col gap-1 border-r border-[#E5E7EB] bg-[#F8FAFC] p-3 sm:flex">
                                    <span className="flex items-center justify-between px-2 py-1.5 text-xs font-bold">
                                        Grow Learning Center
                                        <span className="rounded border border-[#E5E7EB] bg-white px-1 text-[10px] text-slate-400">
                                            &lsaquo;
                                        </span>
                                    </span>
                                    {['Dashboard', 'Tryout / CBT', 'Tagihan', 'Laporan Anak'].map((item, i) => (
                                        <span
                                            key={item}
                                            className={
                                                i === 1
                                                    ? 'rounded-md bg-[#2563EB] px-2 py-1.5 text-xs font-medium text-white'
                                                    : 'rounded-md px-2 py-1.5 text-xs text-slate-500'
                                            }
                                        >
                                            {item}
                                        </span>
                                    ))}
                                    <span className="mt-auto flex items-center gap-2 rounded-md border border-[#E5E7EB] bg-white px-2 py-1.5 text-[11px] text-slate-400">
                                        <kbd className="rounded border border-[#E5E7EB] bg-[#F8FAFC] px-1 font-sans">
                                            Ctrl K
                                        </kbd>
                                        Perintah cepat
                                    </span>
                                </div>
                                <div className="flex-1 p-5">
                                    <p className="text-sm font-bold">Tryout tersedia</p>
                                    <p className="text-xs text-slate-400">Kelas 7A &middot; Dashboard siswa</p>
                                    <div className="mt-4 rounded-lg border border-[#E5E7EB] p-4">
                                        <div className="flex items-start justify-between gap-3">
                                            <div>
                                                <p className="flex flex-wrap items-center gap-2 text-sm font-bold">
                                                    Tryout Matematika Dasar
                                                    <span className="rounded-full bg-[#FEF3C7] px-2 py-0.5 text-[11px] font-medium text-[#92400E]">
                                                        Belum dikerjakan
                                                    </span>
                                                </p>
                                                <p className="mt-0.5 text-xs text-slate-500">
                                                    5 soal &middot; 60 menit &middot; Pilihan ganda A–E
                                                </p>
                                            </div>
                                            <span className="shrink-0 rounded-lg bg-[#2563EB] px-3 py-1.5 text-xs font-medium text-white">
                                                Mulai Tryout
                                            </span>
                                        </div>
                                    </div>
                                    <div className="mt-3 grid gap-3 sm:grid-cols-2">
                                        <div className="rounded-lg border border-[#E5E7EB] p-4">
                                            <p className="text-xs font-medium text-slate-400">Modul terbaru</p>
                                            <p className="mt-1 text-sm font-bold">Matematika Dasar: Bilangan Bulat</p>
                                        </div>
                                        <div className="rounded-lg border border-[#E5E7EB] p-4">
                                            <p className="text-xs font-medium text-slate-400">Laporan nilai</p>
                                            <div className="mt-2 flex h-2 overflow-hidden rounded-full">
                                                <span className="bg-[#059669]" style={{ width: '55%' }} />
                                                <span className="bg-[#EAB308]" style={{ width: '30%' }} />
                                                <span className="bg-[#DC2626]" style={{ width: '15%' }} />
                                            </div>
                                            <p className="mt-2 text-[11px] leading-relaxed text-slate-500">
                                                Hijau tuntas &middot; Kuning cukup &middot; Merah perlu latihan
                                            </p>
                                        </div>
                                    </div>
                                    <p className="mt-4 text-xs text-slate-400">
                                        Nilai dihitung di server setelah ujian selesai.
                                    </p>
                                </div>
                            </div>
                        </div>

                        {/* Social proof: real numbers from the app */}
                        <dl className="mx-auto mt-14 grid max-w-4xl grid-cols-2 gap-6 border-t border-[#E5E7EB] pt-10 sm:grid-cols-4">
                            {STATS.map((s) => (
                                <div key={s.label}>
                                    <dt className="sr-only">{s.label}</dt>
                                    <dd className="text-3xl font-extrabold tracking-tight">{s.value}</dd>
                                    <dd className="mt-1 text-xs leading-relaxed text-slate-500">{s.label}</dd>
                                </div>
                            ))}
                        </dl>
                    </div>
                </section>

                {/* Features */}
                <section id="fitur" className="bg-white py-20 sm:py-24">
                    <div className="mx-auto max-w-6xl px-6">
                        <h2 className="max-w-xl text-3xl font-extrabold tracking-tight sm:text-4xl">
                            Semua yang dibutuhkan, dalam satu tempat.
                        </h2>
                        <p className="mt-3 max-w-xl text-base leading-relaxed text-slate-500">
                            Dari tryout sampai laporan orang tua — dirancang untuk siswa, guru, dan admin.
                        </p>
                        <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                            {FEATURES.map((f) => (
                                <div key={f.title} className="rounded-lg border border-[#E5E7EB] bg-white p-6">
                                    <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-[#EFF6FF] text-[#2563EB]">
                                        {f.icon}
                                    </span>
                                    <h3 className="mt-4 font-bold">{f.title}</h3>
                                    <p className="mt-2 text-sm leading-relaxed text-slate-500">{f.body}</p>
                                </div>
                            ))}
                        </div>
                    </div>
                </section>

                {/* How it works */}
                <section className="bg-[#F8FAFC] py-20 sm:py-24">
                    <div className="mx-auto max-w-6xl px-6">
                        <h2 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Cara kerja</h2>
                        <p className="mt-3 text-base text-slate-500">Empat langkah dari masuk sampai melihat hasil.</p>
                        <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
                            {STEPS.map((s) => (
                                <div key={s.n} className="relative rounded-lg border border-[#E5E7EB] bg-white p-6">
                                    <span className="flex h-9 w-9 items-center justify-center rounded-full bg-[#2563EB] text-sm font-bold text-white">
                                        {s.n}
                                    </span>
                                    <h3 className="mt-4 font-bold">{s.title}</h3>
                                    <p className="mt-2 text-sm leading-relaxed text-slate-500">{s.body}</p>
                                </div>
                            ))}
                        </div>
                    </div>
                </section>

                {/* Security band */}
                <section className="mx-auto max-w-6xl px-6 py-20 sm:py-24">
                    <div className="rounded-lg border border-[#E5E7EB] bg-white p-8 sm:p-10">
                        <span className="inline-flex h-10 w-10 items-center justify-center rounded-lg bg-[#ECFDF5] text-[#059669]">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="h-5 w-5">
                                <path
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                    d="M12 2 4 5.5v5c0 5 3.4 9.4 8 10.5 4.6-1.1 8-5.5 8-10.5v-5L12 2ZM9 12l2 2 4-4"
                                />
                            </svg>
                        </span>
                        <h2 className="mt-4 text-2xl font-extrabold tracking-tight">Aman by design.</h2>
                        <p className="mt-3 max-w-2xl text-base leading-relaxed text-slate-500">
                            Akun admin dan guru dilindungi MFA, data pribadi terenkripsi, dan semua aktivitas penting
                            tercatat di audit log. Soal dan kunci jawaban tidak pernah dikirim ke siswa selama ujian
                            berjalan.
                        </p>
                    </div>
                </section>

                {/* Final CTA */}
                <section className="border-t border-[#E5E7EB] bg-[#F8FAFC] py-20 text-center sm:py-24">
                    <div className="mx-auto max-w-6xl px-6">
                        <h2 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Siap mulai belajar?</h2>
                        <p className="mx-auto mt-3 max-w-md text-base text-slate-500">
                            Masuk dengan akun yang sudah diberikan oleh lembaga.
                        </p>
                        <Link
                            href="/login"
                            className="mt-8 inline-block rounded-lg bg-[#2563EB] px-6 py-3 text-sm font-medium text-white shadow-md transition hover:bg-[#1D4ED8]"
                        >
                            Masuk
                        </Link>
                    </div>
                </section>
            </main>

            <footer className="border-t border-[#E5E7EB] bg-white">
                <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-2 px-6 py-8 text-sm text-slate-500 sm:flex-row sm:items-center">
                    <span className="font-bold text-[#0F172A]">Grow Learning Center</span>
                    <span>Platform belajar &amp; manajemen bimbel.</span>
                    <span>&copy; 2026 Grow Learning Center</span>
                </div>
            </footer>
        </div>
    );
}
