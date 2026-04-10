import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { UserPlus, Shield, User, MoreVertical, Trash2, Edit2 } from 'lucide-react';
import { api } from '../lib/api';
import { cn } from '../lib/utils';

export function UserManagement() {
    const [users, setUsers] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        api.get('/users')
            .then(data => {
                setUsers(data);
                setLoading(false);
            })
            .catch(err => {
                console.error("Failed to fetch users:", err);
                setLoading(false);
            });
    }, []);

    return (
        <Layout title="User Control Center">
            <div className="mb-6 flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
                <p className="text-slate-400 text-sm font-medium">Manage platform access, roles, and administrative permissions.</p>
                <button className="flex items-center gap-2 px-5 py-2.5 bg-blue-600 hover:bg-blue-500 text-white rounded-xl text-sm font-black transition-all shadow-lg shadow-blue-600/20 active:scale-95">
                    <UserPlus className="w-4 h-4" />
                    Provision New User
                </button>
            </div>

            <div className="bg-slate-900 rounded-2xl border border-slate-800 overflow-hidden">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-slate-900/50 border-b border-slate-800">
                            <th className="px-6 py-4 text-[10px] font-black text-slate-500 uppercase tracking-widest">User Details</th>
                            <th className="px-6 py-4 text-[10px] font-black text-slate-500 uppercase tracking-widest">Access Level</th>
                            <th className="px-6 py-4 text-[10px] font-black text-slate-500 uppercase tracking-widest">Last Activity</th>
                            <th className="px-6 py-4 text-[10px] font-black text-slate-500 uppercase tracking-widest">Status</th>
                            <th className="px-6 py-4 text-[10px] font-black text-slate-500 uppercase tracking-widest"></th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800">
                        {loading ? (
                            <tr><td colSpan="5" className="px-6 py-10 text-center text-slate-500 font-medium">Synchronizing user registry...</td></tr>
                        ) : users.map((user) => (
                            <tr key={user.id} className="hover:bg-slate-800/30 transition-colors group">
                                <td className="px-6 py-5">
                                    <div className="flex items-center gap-3">
                                        <div className="w-10 h-10 rounded-full bg-slate-800 flex items-center justify-center text-blue-400 border border-slate-700 font-black">
                                            {user.username.charAt(0).toUpperCase()}
                                        </div>
                                        <div>
                                            <p className="text-sm font-bold text-white group-hover:text-blue-400 transition-colors">{user.username}</p>
                                            <p className="text-[10px] text-slate-500 font-medium">{user.username}@cybercorp.internal</p>
                                        </div>
                                    </div>
                                </td>
                                <td className="px-6 py-5">
                                    <div className="flex items-center gap-2">
                                        <Shield className={cn("w-3.5 h-3.5", user.role === 'admin' ? 'text-purple-400' : 'text-blue-400')} />
                                        <span className={cn(
                                            "text-xs font-black uppercase tracking-tight",
                                            user.role === 'admin' ? 'text-purple-400' : 'text-blue-400'
                                        )}>
                                            {user.role}
                                        </span>
                                    </div>
                                </td>
                                <td className="px-6 py-5 text-xs text-slate-500 font-medium italic">
                                    Today, 09:42 AM
                                </td>
                                <td className="px-6 py-5">
                                    <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-green-500/10 text-green-500 text-[10px] font-black border border-green-500/20">
                                        <div className="w-1.5 h-1.5 rounded-full bg-green-500 shadow-[0_0_5px_rgba(34,197,94,0.5)]"></div>
                                        ACTIVE
                                    </span>
                                </td>
                                <td className="px-6 py-5 text-right">
                                    <div className="flex items-center justify-end gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                                        <button className="p-2 hover:bg-slate-700 rounded-lg text-slate-500 hover:text-white transition-all border border-transparent hover:border-slate-600">
                                            <Mail className="w-4 h-4" />
                                        </button>
                                        <button className="p-2 hover:bg-red-500/10 rounded-lg text-slate-500 hover:text-red-400 transition-all border border-transparent hover:border-red-500/20">
                                            <Trash2 className="w-4 h-4" />
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
