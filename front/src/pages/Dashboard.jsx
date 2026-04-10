import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { ShieldAlert, CheckCircle, Clock, Activity, TrendingUp, TrendingDown } from 'lucide-react';
import { api } from '../lib/api';
import { cn } from '../lib/utils';

export function Dashboard() {
    const [stats, setStats] = useState(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        // get the dashbord stats from api
        api.get('/dashboard/stats')
            .then(data => {
                setStats(data);
                setLoading(false);
            })
            .catch(err => console.error("Failed to fetch stats", err));
    }, []);

    if (loading) return <div className="p-8">Loading Dashboard...</div>;

    const cards = [
        {
            label: 'Overall Risk Score',
            value: stats.risk_score?.score ?? 0,
            subValue: stats.risk_score?.level ?? 'N/A',
            icon: Activity,
            color: (stats.risk_score?.score ?? 0) < 50 ? 'text-red-400' : (stats.risk_score?.score ?? 0) < 80 ? 'text-yellow-400' : 'text-green-400',
            bg: 'bg-blue-500/10',
            trend: stats.risk_score?.trend === 'Up' ? 'Rising' : 'Stable'
        },
        {
            label: 'Critical Vulnerabilities',
            value: stats.critical_count ?? 0,
            icon: ShieldAlert,
            color: 'text-red-400',
            bg: 'bg-red-500/10'
        },
        {
            label: 'Open Incidents',
            value: stats.open_incidents ?? 0,
            icon: Clock,
            color: 'text-orange-400',
            bg: 'bg-orange-500/10'
        },
        {
            label: 'Compliance Score',
            value: `${stats.compliance_score ?? 0}%`,
            icon: CheckCircle,
            color: (parseFloat(stats.compliance_score || 0) >= 80) ? 'text-green-400' : (parseFloat(stats.compliance_score || 0) >= 60) ? 'text-yellow-400' : 'text-red-400',
            bg: 'bg-green-500/10'
        },
    ];

    return (
        <Layout title="Executive Overview">
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
                {cards.map((card, i) => (
                    <div key={i} className="bg-slate-900 p-6 rounded-xl border border-slate-800 shadow-sm hover:border-slate-700 transition-colors group">
                        <div className="flex items-center justify-between mb-4">
                            <div className={cn("p-2 rounded-lg transition-colors", card.bg)}>
                                <card.icon className={cn("w-6 h-6", card.color)} />
                            </div>
                            {card.trend && (
                                <span className="text-[10px] font-bold uppercase tracking-wider px-2 py-1 bg-slate-800 rounded-full text-slate-400">
                                    {card.trend}
                                </span>
                            )}
                        </div>
                        <p className="text-sm font-medium text-slate-500 mb-1">{card.label}</p>
                        <div className="flex items-baseline gap-2">
                            <h3 className="text-2xl font-bold text-white">{card.value}</h3>
                            {card.subValue && <span className={cn("text-[10px] font-bold px-2 py-0.5 rounded uppercase", card.color, card.bg)}>{card.subValue}</span>}
                        </div>
                    </div>
                ))}
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 bg-slate-900 rounded-xl border border-slate-800 shadow-sm p-6">
                    <h3 className="text-lg font-semibold text-slate-100 mb-4">Risk Distribution</h3>
                    <div className="h-64 flex items-end justify-between gap-4 px-4">
                        <div className="flex-1 bg-red-500/20 border border-red-500/20 rounded-t-lg relative group h-[40%] hover:bg-red-500/30 transition-colors">
                            <div className="absolute inset-x-0 bottom-full mb-2 text-center text-[10px] font-bold text-red-400 opacity-0 group-hover:opacity-100 transition-opacity">Critical</div>
                        </div>
                        <div className="flex-1 bg-orange-500/20 border border-orange-500/20 rounded-t-lg relative group h-[60%] hover:bg-orange-500/30 transition-colors">
                            <div className="absolute inset-x-0 bottom-full mb-2 text-center text-[10px] font-bold text-orange-400 opacity-0 group-hover:opacity-100 transition-opacity">High</div>
                        </div>
                        <div className="flex-1 bg-yellow-500/20 border border-yellow-500/20 rounded-t-lg relative group h-[50%] hover:bg-yellow-500/30 transition-colors">
                            <div className="absolute inset-x-0 bottom-full mb-2 text-center text-[10px] font-bold text-yellow-400 opacity-0 group-hover:opacity-100 transition-opacity">Medium</div>
                        </div>
                        <div className="flex-1 bg-green-500/20 border border-green-500/20 rounded-t-lg relative group h-[20%] hover:bg-green-500/30 transition-colors">
                            <div className="absolute inset-x-0 bottom-full mb-2 text-center text-[10px] font-bold text-green-400 opacity-0 group-hover:opacity-100 transition-opacity">Low</div>
                        </div>
                    </div>
                    <div className="flex justify-between mt-4 text-[10px] text-slate-500 font-bold uppercase tracking-wider px-4">
                        <span>Critical</span>
                        <span>High</span>
                        <span>Medium</span>
                        <span>Low</span>
                    </div>
                </div>

                <div className="bg-slate-900 rounded-xl border border-slate-800 shadow-sm p-6">
                    <h3 className="text-lg font-semibold text-slate-100 mb-4">Latest Scan Activity</h3>
                    <div className="space-y-4">
                        {[
                            { type: 'Automated', status: 'Completed', time: '2h ago' },
                            { type: 'Manual', status: 'Completed', time: '5h ago' },
                            { type: 'Patch Verification', status: 'Failed', time: '1d ago' },
                        ].map((scan, i) => (
                            <div key={i} className="flex items-center gap-3 p-3 rounded-xl border border-slate-800/50 hover:bg-slate-800/50 transition-colors">
                                <div className={cn("w-2 h-2 rounded-full", scan.status === 'Completed' ? 'bg-green-500' : 'bg-red-500')}></div>
                                <div className="flex-1">
                                    <p className="text-sm font-medium text-slate-200">{scan.type} Scan</p>
                                    <p className="text-xs text-slate-500">{scan.status} • {scan.time}</p>
                                </div>
                            </div>
                        ))}
                    </div>
                    <button
                        onClick={() => api.post('/scan', {}).then(() => alert('Scan triggered!'))}
                        className="w-full mt-6 py-2.5 px-4 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all shadow-lg shadow-blue-500/20"
                    >
                        Trigger New Scan
                    </button>
                </div>
            </div>
        </Layout>
    );
}
