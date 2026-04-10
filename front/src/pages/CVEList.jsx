import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { Search, ExternalLink, ShieldAlert, Calendar, BarChart3 } from 'lucide-react';
import { api } from '../lib/api';
import { cn } from '../lib/utils';

export function CVEList() {
    const [cves, setCves] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        api.get('/cves')
            .then(data => {
                const items = Array.isArray(data) ? data : [];
                setCves(items);
                setLoading(false);
            })
            .catch(err => {
                console.error("Failed to fetch CVEs:", err);
                setLoading(false);
            });
    }, []);

    const getCVSSColor = (score) => {
        if (!score) return 'text-slate-500 bg-slate-500/10 border-slate-500/20';
        if (score >= 9.0) return 'text-red-400 bg-red-500/10 border-red-500/20';
        if (score >= 7.0) return 'text-orange-400 bg-orange-500/10 border-orange-500/20';
        if (score >= 4.0) return 'text-yellow-400 bg-yellow-500/10 border-yellow-500/20';
        return 'text-green-400 bg-green-500/10 border-green-500/20';
    };

    return (
        <Layout title="Latest Global CVEs">
            <div className="mb-6 flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
                <p className="text-slate-400 text-sm font-medium">Monitoring the latest vulnerability disclosures in real-time.</p>
                <div className="relative">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
                    <input
                        type="text"
                        placeholder="Search CVE ID or Keyword..."
                        className="pl-10 pr-4 py-2.5 bg-slate-900 border border-slate-800 rounded-xl text-sm w-72 focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-slate-200"
                    />
                </div>
            </div>

            <div className="grid grid-cols-1 gap-4">
                {loading ? (
                    <div className="py-20 text-center text-slate-500 bg-slate-900 rounded-2xl border border-slate-800">
                        <div className="animate-spin w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full mx-auto mb-4"></div>
                        <p className="font-medium">Fetching latest security intelligence...</p>
                    </div>
                ) : cves.length === 0 ? (
                    <div className="py-20 text-center text-slate-500 bg-slate-900 rounded-2xl border border-slate-800">
                        <ShieldAlert className="w-12 h-12 text-slate-700 mx-auto mb-4" />
                        <p className="font-medium">No CVE data available at the moment.</p>
                    </div>
                ) : cves.map((cve, i) => (
                    <div key={cve.id || i} className="bg-slate-900 p-6 rounded-xl border border-slate-800 hover:border-slate-700 transition-all group">
                        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
                            <div className="flex-1">
                                <div className="flex items-center gap-3 mb-2">
                                    <h3 className="text-lg font-black text-white tracking-tight group-hover:text-blue-400 transition-colors uppercase">
                                        {cve.id}
                                    </h3>
                                    <span className={cn(
                                        "px-2 py-0.5 rounded-full text-[9px] font-black border uppercase flex items-center gap-1",
                                        cve.severity === 'HIGH' || cve.severity === 'CRITICAL' ? 'text-red-400 bg-red-400/10 border-red-500/20' :
                                            cve.severity === 'MODERATE' ? 'text-yellow-400 bg-yellow-400/10 border-yellow-500/20' :
                                                'text-slate-400 bg-slate-400/10 border-slate-500/20'
                                    )}>
                                        {cve.severity}
                                    </span>
                                    {cve.aliases && cve.aliases.length > 0 && (
                                        <div className="flex gap-1.5">
                                            {cve.aliases.map(alias => (
                                                <span key={alias} className="px-2 py-0.5 rounded-full text-[9px] font-bold bg-slate-800 text-slate-400 border border-slate-700 uppercase">
                                                    {alias}
                                                </span>
                                            ))}
                                        </div>
                                    )}
                                </div>
                                <p className="text-slate-400 text-sm leading-relaxed mb-4 font-medium line-clamp-3 italic">
                                    {cve.details || "No description available for this vulnerability."}
                                </p>
                                <div className="flex flex-wrap gap-4">
                                    <div className="flex items-center gap-1.5 text-[10px] font-bold text-slate-500 uppercase tracking-widest">
                                        <Calendar className="w-3.5 h-3.5" />
                                        Published: {cve.published ? new Date(cve.published).toLocaleDateString() : 'Unknown'}
                                    </div>
                                    <div className="flex items-center gap-1.5 text-[10px] font-bold text-slate-500 uppercase tracking-widest">
                                        <Calendar className="w-3.5 h-3.5" />
                                        Modified: {cve.modified ? new Date(cve.modified).toLocaleDateString() : 'Unknown'}
                                    </div>
                                </div>
                            </div>
                            <div className="flex items-center gap-3">
                                <a
                                    href={`https://nvd.nist.gov/vuln/detail/${cve.aliases?.[0] || cve.id}`}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 rounded-xl text-xs font-bold transition-all border border-slate-700 flex items-center gap-2 group/link"
                                >
                                    NVD Details
                                    <ExternalLink className="w-3.5 h-3.5 group-hover/link:translate-x-0.5 group-hover/link:-translate-y-0.5 transition-transform" />
                                </a>
                                <button className="px-4 py-2 bg-blue-600/10 hover:bg-blue-600/20 text-blue-400 rounded-xl text-xs font-bold transition-all border border-blue-500/20 active:scale-95">
                                    Create Internal Ticket
                                </button>
                            </div>
                        </div>
                    </div>
                ))}
            </div>
        </Layout>
    );
}
