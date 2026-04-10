import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Layout } from '../components/Layout';
import { ShieldCheck, Server, Laptop, Smartphone, ArrowLeft, Activity, Info, AlertTriangle } from 'lucide-react';
import { api } from '../lib/api';
import { cn } from '../lib/utils';

const iconMap = {
    'Server': Server,
    'Workstation': Laptop,
    'VM': Server,
    'Mobile': Smartphone
};

const colorMap = {
    'Server': { color: 'text-blue-400', bg: 'bg-blue-500/10' },
    'Workstation': { color: 'text-green-400', bg: 'bg-green-500/10' },
    'VM': { color: 'text-yellow-400', bg: 'bg-yellow-500/10' },
    'Mobile': { color: 'text-purple-400', bg: 'bg-purple-500/10' }
};

export function AssetDetails() {
    const { id } = useParams();
    const navigate = useNavigate();
    const [asset, setAsset] = useState(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        // fetch the asset information by ID
        api.get(`/assets/${id}`)
            .then(data => {
                setAsset(data);
                setLoading(false);
            })
            .catch(err => {
                setError(err.message);
                setLoading(false);
            });
    }, [id]);

    if (loading) {
        return (
            <Layout title="Asset Details">
                <div className="flex items-center justify-center py-20">
                    <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
                </div>
            </Layout>
        );
    }

    if (error || !asset) {
        return (
            <Layout title="Asset Details">
                <div className="text-center py-20">
                    <AlertTriangle className="w-12 h-12 text-red-500 mx-auto mb-4" />
                    <h3 className="text-xl font-bold text-white mb-2">Error Loading Asset</h3>
                    <p className="text-slate-400 mb-6">{error || 'Asset not found'}</p>
                    <button
                        onClick={() => navigate('/inventory')}
                        className="px-6 py-2 bg-slate-800 text-white rounded-lg hover:bg-slate-700 transition-colors"
                    >
                        Return to Inventory
                    </button>
                </div>
            </Layout>
        );
    }

    const Icon = iconMap[asset.type] || Server;
    const style = colorMap[asset.type] || colorMap['Server'];

    return (
        <Layout title={`Asset: ${asset.name}`}>
            <button
                onClick={() => navigate('/inventory')}
                className="flex items-center gap-2 text-slate-400 hover:text-white transition-colors mb-6 group"
            >
                <ArrowLeft className="w-4 h-4 group-hover:-translate-x-1 transition-transform" />
                <span className="text-sm font-medium">Back to Inventory</span>
            </button>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 space-y-6">
                    {/* General Info */}
                    <div className="bg-slate-900 border border-slate-800 rounded-3xl p-8 relative overflow-hidden">
                        <div className="absolute top-0 right-0 p-8 opacity-5">
                            <Icon size={120} />
                        </div>

                        <div className="flex items-center gap-4 mb-8">
                            <div className={cn("p-4 rounded-2xl", style.bg)}>
                                <Icon className={cn("w-8 h-8", style.color)} />
                            </div>
                            <div>
                                <h2 className="text-3xl font-black text-white">{asset.name}</h2>
                                <p className="text-slate-400 font-medium">System ID: ASSET-{asset.id.toString().padStart(4, '0')}</p>
                            </div>
                        </div>

                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-8">
                            <div className="space-y-1">
                                <p className="text-[10px] font-black text-slate-500 uppercase tracking-widest">Operating System</p>
                                <p className="text-lg font-bold text-white">{asset.os}</p>
                            </div>
                            <div className="space-y-1">
                                <p className="text-[10px] font-black text-slate-500 uppercase tracking-widest">Asset Category</p>
                                <p className="text-lg font-bold text-white">{asset.type}</p>
                            </div>
                            <div className="space-y-1">
                                <p className="text-[10px] font-black text-slate-500 uppercase tracking-widest">Status</p>
                                <span className={cn(
                                    "inline-block text-xs font-bold px-3 py-1 rounded-full uppercase border mt-1",
                                    asset.status === 'Secure' ? 'bg-green-500/10 text-green-400 border-green-500/20' :
                                        asset.status === 'Vulnerable' ? 'bg-red-500/10 text-red-400 border-red-500/20' :
                                            'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'
                                )}>
                                    {asset.status}
                                </span>
                            </div>
                            <div className="space-y-1">
                                <p className="text-[10px] font-black text-slate-500 uppercase tracking-widest">Last Scanned</p>
                                <p className="text-lg font-bold text-white">{new Date(asset.UpdatedAt).toLocaleDateString()}</p>
                            </div>
                        </div>
                    </div>

                    {/* Extended Details / Mock */}
                    <div className="bg-slate-900 border border-slate-800 rounded-3xl p-8">
                        <div className="flex items-center gap-2 mb-6">
                            <Info className="w-5 h-5 text-blue-500" />
                            <h3 className="text-xl font-bold text-white">Security Assessment</h3>
                        </div>
                        <p className="text-slate-400 leading-relaxed mb-6">
                            This asset has been assessed for multiple common vulnerabilities. Current scanning indicates that its security posture is consistent with established enterprise standards. No critical threats are currently active on this node.
                        </p>
                        <div className="p-4 bg-slate-950 border border-slate-800 rounded-2xl">
                            <div className="flex justify-between items-center text-sm mb-2">
                                <span className="text-slate-400">Security Score</span>
                                <span className="text-green-400 font-bold">94/100</span>
                            </div>
                            <div className="w-full bg-slate-800 h-2 rounded-full overflow-hidden">
                                <div className="bg-green-500 h-full w-[94%] shadow-[0_0_10px_rgba(34,197,94,0.3)]"></div>
                            </div>
                        </div>
                    </div>
                </div>

                <div className="space-y-6">
                    {/* Activity Feed / Mock */}
                    <div className="bg-slate-900 border border-slate-800 rounded-3xl p-6">
                        <div className="flex items-center gap-2 mb-6">
                            <Activity className="w-5 h-5 text-purple-500" />
                            <h3 className="text-lg font-bold text-white">Recent Activity</h3>
                        </div>
                        <div className="space-y-6">
                            {[
                                { event: 'System Scan', time: '2 hours ago', status: 'Completed' },
                                { event: 'Patch Applied', time: '1 day ago', status: 'Success' },
                                { event: 'Node Registered', time: '5 days ago', status: 'System' },
                            ].map((item, i) => (
                                <div key={i} className="flex gap-4 relative">
                                    {i !== 2 && <div className="absolute left-[7px] top-6 bottom-[-16px] w-[2px] bg-slate-800"></div>}
                                    <div className="w-4 h-4 rounded-full bg-slate-800 border-2 border-slate-700 z-10 mt-1"></div>
                                    <div className="space-y-1">
                                        <p className="text-sm font-bold text-white leading-none">{item.event}</p>
                                        <p className="text-xs text-slate-500">{item.time} • <span className="text-slate-400">{item.status}</span></p>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            </div>
        </Layout>
    );
}
