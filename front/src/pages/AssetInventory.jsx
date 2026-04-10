import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { ShieldCheck, Server, Laptop, Smartphone, Search, Filter, Plus, X } from 'lucide-react';
import { Link } from 'react-router-dom';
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

export function AssetInventory() {
    const [assets, setAssets] = useState([]);
    const [loading, setLoading] = useState(true);
    const [stats, setStats] = useState({ total_assets: 0, active_devices: 0 });
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [newAsset, setNewAsset] = useState({
        name: '',
        type: 'Server',
        os: '',
        status: 'Secure'
    });

    const fetchAssets = () => {
        // fetch all assets here
        api.get('/assets')
            .then(data => {
                setAssets(Array.isArray(data) ? data : []);
                setLoading(false);
            })
            .catch(err => console.error("Failed to fetch assets:", err));
    };

    const fetchStats = () => {
        // fetch stats for the top cards
        api.get('/dashboard/stats')
            .then(data => setStats(data))
            .catch(err => console.error("Failed to fetch stats:", err));
    };

    useEffect(() => {
        fetchAssets();
        fetchStats();
    }, []);

    const handleAddAsset = async (e) => {
        // add a new asset to the database
        e.preventDefault();
        try {
            await api.post('/assets', newAsset);
            setIsModalOpen(false);
            setNewAsset({ name: '', type: 'Server', os: '', status: 'Secure' });
            fetchAssets();
            fetchStats();
        } catch (err) {
            console.error("Failed to add asset:", err);
            alert("Failed to add asset. Please try again.");
        }
    };

    return (
        <Layout title="Global Asset Inventory">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
                {[
                    { label: 'Total Assets', value: stats.total_assets, change: '+1' },
                    { label: 'Active Devices', value: stats.active_devices, change: '+1' },
                    { label: 'Cloud Resources', value: '0', change: '0' },
                ].map((stat, i) => (
                    <div key={i} className="bg-slate-900 p-6 rounded-xl border border-slate-800 shadow-sm">
                        <p className="text-sm font-medium text-slate-500 mb-1">{stat.label}</p>
                        <div className="flex items-end gap-2">
                            <h3 className="text-2xl font-bold text-white">{stat.value}</h3>
                            <span className="text-xs font-bold text-green-400 mb-1">{stat.change}</span>
                        </div>
                    </div>
                ))}
            </div>

            <div className="mb-6 flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
                <div className="flex gap-2">
                    <div className="relative">
                        <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
                        <input
                            type="text"
                            placeholder="Filter assets..."
                            className="pl-10 pr-4 py-2.5 bg-slate-900 border border-slate-800 rounded-xl text-sm w-72 focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-slate-200"
                        />
                    </div>
                </div>
                <div className="flex gap-4">
                    <button
                        onClick={() => api.post('/scan', {}).then(() => alert('Network scan started!'))}
                        className="flex items-center gap-2 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-sm font-bold transition-all border border-slate-700"
                    >
                        Run Network Scan
                    </button>
                    <button
                        onClick={() => setIsModalOpen(true)}
                        className="flex items-center gap-2 px-4 py-2.5 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all shadow-lg shadow-blue-500/20"
                    >
                        <Plus className="w-4 h-4" />
                        Add New Asset
                    </button>
                </div>
            </div>

            {isModalOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm">
                    <div className="bg-slate-900 border border-slate-800 rounded-3xl w-full max-w-md shadow-2xl relative overflow-hidden">
                        <div className="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-transparent via-blue-500 to-transparent opacity-50"></div>

                        <div className="p-8">
                            <div className="flex justify-between items-center mb-6">
                                <h3 className="text-xl font-black text-white uppercase tracking-tight">Add New Asset</h3>
                                <button onClick={() => setIsModalOpen(false)} className="text-slate-500 hover:text-white transition-colors">
                                    <X className="w-5 h-5" />
                                </button>
                            </div>

                            <form onSubmit={handleAddAsset} className="space-y-4">
                                <div className="space-y-1">
                                    <label className="text-[10px] font-black text-slate-500 uppercase tracking-widest ml-1">Asset Name</label>
                                    <input
                                        type="text"
                                        required
                                        value={newAsset.name}
                                        onChange={(e) => setNewAsset({ ...newAsset, name: e.target.value })}
                                        className="w-full px-4 py-3 bg-slate-950 border border-slate-800 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-white font-medium"
                                        placeholder="e.g. Workstation-01"
                                    />
                                </div>

                                <div className="grid grid-cols-2 gap-4">
                                    <div className="space-y-1">
                                        <label className="text-[10px] font-black text-slate-500 uppercase tracking-widest ml-1">Type</label>
                                        <select
                                            value={newAsset.type}
                                            onChange={(e) => setNewAsset({ ...newAsset, type: e.target.value })}
                                            className="w-full px-4 py-3 bg-slate-950 border border-slate-800 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-white font-medium"
                                        >
                                            <option value="Server">Server</option>
                                            <option value="Workstation">Workstation</option>
                                            <option value="VM">VM</option>
                                            <option value="Mobile">Mobile</option>
                                        </select>
                                    </div>
                                    <div className="space-y-1">
                                        <label className="text-[10px] font-black text-slate-500 uppercase tracking-widest ml-1">Status</label>
                                        <select
                                            value={newAsset.status}
                                            onChange={(e) => setNewAsset({ ...newAsset, status: e.target.value })}
                                            className="w-full px-4 py-3 bg-slate-950 border border-slate-800 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-white font-medium"
                                        >
                                            <option value="Secure">Secure</option>
                                            <option value="Vulnerable">Vulnerable</option>
                                            <option value="In Review">In Review</option>
                                        </select>
                                    </div>
                                </div>

                                <div className="space-y-1">
                                    <label className="text-[10px] font-black text-slate-500 uppercase tracking-widest ml-1">Operating System</label>
                                    <input
                                        type="text"
                                        required
                                        value={newAsset.os}
                                        onChange={(e) => setNewAsset({ ...newAsset, os: e.target.value })}
                                        className="w-full px-4 py-3 bg-slate-950 border border-slate-800 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-white font-medium"
                                        placeholder="e.g. Windows 11, Ubuntu 22.04"
                                    />
                                </div>

                                <button
                                    type="submit"
                                    className="w-full mt-4 py-4 bg-blue-600 hover:bg-blue-500 text-white font-black rounded-xl transition-all shadow-lg shadow-blue-600/20 active:scale-[0.98]"
                                >
                                    Register Asset
                                </button>
                            </form>
                        </div>
                    </div>
                </div>
            )}

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {loading ? (
                    <div className="col-span-full py-20 text-center text-slate-500">Loading assets...</div>
                ) : assets.map((asset, i) => {
                    const Icon = iconMap[asset.type] || Server;
                    const style = colorMap[asset.type] || colorMap['Server'];

                    return (
                        <div key={asset.id || i} className="bg-slate-900 p-6 rounded-xl border border-slate-800 shadow-sm hover:border-slate-700 transition-colors group">
                            <div className="flex items-start justify-between mb-4">
                                <div className={cn("p-2.5 rounded-xl transition-colors", style.bg)}>
                                    <Icon className={cn("w-6 h-6", style.color)} />
                                </div>
                                <span className={cn(
                                    "text-[10px] font-bold px-2 py-0.5 rounded-full uppercase border",
                                    asset.status === 'Secure' ? 'bg-green-500/10 text-green-400 border-green-500/20' :
                                        asset.status === 'Vulnerable' ? 'bg-red-500/10 text-red-400 border-red-500/20' :
                                            'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'
                                )}>
                                    {asset.status}
                                </span>
                            </div>
                            <h4 className="text-base font-bold text-white mb-1">{asset.name}</h4>
                            <div className="space-y-2 mb-6">
                                <div className="flex justify-between text-xs">
                                    <span className="text-slate-500 font-medium">Type</span>
                                    <span className="text-slate-300 font-semibold">{asset.type}</span>
                                </div>
                                <div className="flex justify-between text-xs">
                                    <span className="text-slate-500 font-medium">OS</span>
                                    <span className="text-slate-300 font-semibold">{asset.os}</span>
                                </div>
                            </div>
                            <Link
                                to={`/inventory/${asset.id}`}
                                className="w-full py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg text-xs font-bold transition-colors border border-slate-700 text-center block"
                            >
                                View Asset Details
                            </Link>
                        </div>
                    );
                })}
            </div>
        </Layout>
    );
}
