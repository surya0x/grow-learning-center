import { usePage } from '@inertiajs/react';

interface LogRow {
    action: string;
    entity: string;
    entity_id: string;
    detail: string;
    ip_address: string;
    created_at: string;
}

interface PageProps {
    auditLogs?: LogRow[];
    [key: string]: unknown;
}

export default function AuditLog() {
    const { auditLogs } = usePage<PageProps>().props;
    return (
        <div className="min-h-screen bg-[#F8FAFC] font-sans text-[#0F172A]">
            <header className="border-b border-[#E5E7EB] bg-white px-6 py-3">
                <h1 className="text-lg font-bold">Security Audit Log</h1>
                <p className="text-xs text-slate-500">Append-only — entri tidak dapat diubah atau dihapus.</p>
            </header>
            <main className="mx-auto max-w-4xl px-6 py-8">
                <div className="overflow-x-auto rounded-lg border border-[#E5E7EB] bg-white">
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-[#E5E7EB] text-xs text-slate-500">
                                <th className="px-4 py-2">Waktu</th>
                                <th className="px-4 py-2">Aksi</th>
                                <th className="px-4 py-2">Entitas</th>
                                <th className="px-4 py-2">Detail</th>
                                <th className="px-4 py-2">IP</th>
                            </tr>
                        </thead>
                        <tbody>
                            {(auditLogs ?? []).map((row, i) => (
                                <tr key={i} className="border-b border-[#E5E7EB] last:border-0">
                                    <td className="px-4 py-2 font-mono text-xs">{row.created_at}</td>
                                    <td className="px-4 py-2 font-medium">{row.action}</td>
                                    <td className="px-4 py-2">{row.entity} {row.entity_id}</td>
                                    <td className="px-4 py-2 text-slate-600">{row.detail}</td>
                                    <td className="px-4 py-2 font-mono text-xs">{row.ip_address}</td>
                                </tr>
                            ))}
                            {(auditLogs ?? []).length === 0 && (
                                <tr>
                                    <td colSpan={5} className="px-4 py-6 text-center text-slate-400">Belum ada entri audit.</td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                <a href="/dashboard" className="mt-6 inline-block text-sm text-[#2563EB]">← Kembali ke Dashboard</a>
            </main>
        </div>
    );
}
