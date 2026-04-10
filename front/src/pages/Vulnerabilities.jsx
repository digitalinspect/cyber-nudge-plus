import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { Search, Filter, ChevronRight, AlertCircle } from 'lucide-react';
import { api } from '../lib/api';
import { cn } from '../lib/utils';

export function Vulnerabilities() {
    const [vulns, setVulns] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        api.get('/vulnerabilities')
            .then(data => {
                setVulns(data);
                setLoading(false);
            })
            .catch(err => console.error("Failed to fetch vulnerabilities", err));
    }, []);

    const getSeverityColor = (sev) => {
        switch (sev.toLowerCase()) {
            case 'critical': return 'bg-red-500/10 text-red-400 border-red-500/20';
            case 'high': return 'bg-orange-500/10 text-orange-400 border-orange-500/20';
            case 'medium': return 'bg-yellow-500/10 text-yellow-400 border-yellow-500/20';
            default: return 'bg-green-500/10 text-green-400 border-green-500/20';
        }
    };

    return (
        <Layout title="Vulnerability Management">
            <div className="mb-6 flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
                <div className="flex gap-2">
                    <div className="relative">
                        <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
                        <input type="text" placeholder="Search vulnerabilities..." className="pl-10 pr-4 py-2 bg-slate-900 border border-slate-800 rounded-lg text-sm w-72 focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-slate-200" />
                    </div>
                    <button className="flex items-center gap-2 px-3 py-2 border border-slate-800 rounded-lg text-sm font-medium hover:bg-slate-800 text-slate-300 transition-colors">
                        <Filter className="w-4 h-4" />
                        Filter
                    </button>
                </div>
                <div className="flex gap-2 text-[10px] font-bold text-slate-500 uppercase tracking-widest">
                    <span>Sort by:</span>
                    <button className="text-blue-400 hover:text-blue-300 transition-colors">Severity</button>
                </div>
            </div>

            <div className="bg-slate-900 rounded-xl border border-slate-800 shadow-sm overflow-hidden">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-slate-900/50 border-b border-slate-800">
                            <th className="px-6 py-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">ID</th>
                            <th className="px-6 py-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">Vulnerability</th>
                            <th className="px-6 py-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">Severity</th>
                            <th className="px-6 py-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">Affected System</th>
                            <th className="px-6 py-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider">Status</th>
                            <th className="px-6 py-4 text-[10px] font-bold text-slate-500 uppercase tracking-wider"></th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800">
                        {loading ? (
                            <tr><td colSpan="6" className="px-6 py-10 text-center text-slate-500">Loading data...</td></tr>
                        ) : vulns.map((v) => (
                            <tr key={v.id} className="hover:bg-slate-800/30 transition-colors group cursor-pointer">
                                <td className="px-6 py-4 text-sm font-medium text-slate-400 font-mono tracking-tighter">VULN-{String(v.id).padStart(3, '0')}</td>
                                <td className="px-6 py-4">
                                    <p className="text-sm font-bold text-slate-200 group-hover:text-white transition-colors">{v.name}</p>
                                    <p className="text-xs text-slate-500 mt-0.5">{v.cve !== 'N/A' ? v.cve : 'No CVE Assigned'}</p>
                                </td>
                                <td className="px-6 py-4">
                                    <span className={cn("px-2.5 py-1 rounded-full text-[10px] font-black border uppercase", getSeverityColor(v.severity))}>
                                        {v.severity}
                                    </span>
                                </td>
                                <td className="px-6 py-4 text-sm text-slate-400 font-medium">{v.affected_system}</td>
                                <td className="px-6 py-4 text-sm">
                                    <span className={cn(
                                        "flex items-center gap-2 text-xs font-bold",
                                        v.status === 'Resolved' ? 'text-green-400' : v.status === 'In Progress' ? 'text-blue-400' : 'text-slate-400'
                                    )}>
                                        <div className={cn("w-2 h-2 rounded-full shadow-sm",
                                            v.status === 'Resolved' ? 'bg-green-500' : v.status === 'In Progress' ? 'bg-blue-500' : 'bg-slate-600'
                                        )}></div>
                                        {v.status}
                                    </span>
                                </td>
                                <td className="px-6 py-4 text-right">
                                    <button className="p-2 hover:bg-slate-800 rounded-lg text-slate-600 group-hover:text-slate-300 transition-all">
                                        <ChevronRight className="w-5 h-5 group-hover:translate-x-0.5 transition-transform" />
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
