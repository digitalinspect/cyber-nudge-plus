import React from 'react';
import { Link, NavLink, useLocation, useNavigate } from 'react-router-dom';
import { LayoutDashboard, ShieldAlert, FileCheck, HardDrive, Newspaper, LogOut, Globe, Users, Shield, Target, AlertTriangle, Brain, Zap, BarChart3, FileText, Plug, Monitor, Download } from 'lucide-react';
import { cn } from '../lib/utils';

const navItems = [
    { icon: LayoutDashboard, label: 'Dashboard', path: '/' },
    { icon: Shield, label: 'NIST CSF 2.0', path: '/nist' },
    { icon: Target, label: 'Risk Assessments', path: '/risk-assessments' },
    { icon: AlertTriangle, label: 'Incidents', path: '/incidents' },
    { icon: ShieldAlert, label: 'Vulnerabilities', path: '/vulnerabilities' },
    { icon: FileCheck, label: 'Compliance', path: '/compliance' },
    { icon: HardDrive, label: 'Asset Inventory', path: '/inventory' },
    { icon: Brain, label: 'Nudges', path: '/nudges' },
    { icon: BarChart3, label: 'Behavior', path: '/behavior' },
    { icon: FileText, label: 'Reports', path: '/reports' },
    { icon: Plug, label: 'Integrations', path: '/integrations' },
    { icon: Monitor, label: 'Client Devices', path: '/client-devices' },
    { icon: Download, label: 'Download Agent', path: '/download-agent' },
    { icon: Newspaper, label: 'Latest News', path: '/news' },
    { icon: Globe, label: 'Global CVEs', path: '/cves' },
    { icon: Users, label: 'User Control', path: '/users' },
];

export function Sidebar() {
    const location = useLocation();
    const navigate = useNavigate();
    const user = JSON.parse(localStorage.getItem('user') || '{"username": "Cyber Analyst"}');

    const handleLogout = () => {
        localStorage.removeItem('user');
        localStorage.removeItem('token');
        navigate('/login');
    };

    return (
        <aside className="fixed left-0 top-0 h-full w-72 bg-slate-900/50 backdrop-blur-3xl border-r border-slate-800 flex flex-col z-50">
            <div className="p-8 pb-4">
                <div className="flex items-center gap-3 px-2 mb-8 group cursor-default">
                    <div className="w-10 h-10 bg-blue-600 rounded-2xl flex items-center justify-center shadow-lg shadow-blue-600/30 group-hover:scale-110 transition-transform duration-300">
                        <Shield className="w-6 h-6 text-white" />
                    </div>
                    <div>
                        <h1 className="text-xl font-black text-white tracking-tight">CyberRange</h1>
                        <div className="flex items-center gap-1">
                            <div className="w-1.5 h-1.5 rounded-full bg-green-500 animate-pulse"></div>
                            <span className="text-[10px] font-black text-slate-500 uppercase tracking-widest">Core Active</span>
                        </div>
                    </div>
                </div>

                <div className="px-2 mb-4">
                    <p className="text-[10px] font-black text-slate-600 uppercase tracking-widest ml-2 mb-4">Command Center</p>
                    <nav className="space-y-1">
                        {navItems.map((item) => (
                            <Link
                                key={item.path}
                                to={item.path}
                                className={cn(
                                    "flex items-center gap-3 px-4 py-3 rounded-2xl transition-all duration-300 group",
                                    location.pathname === item.path
                                        ? "bg-blue-600 text-white shadow-xl shadow-blue-600/20"
                                        : "text-slate-400 hover:bg-slate-800 hover:text-white"
                                )}
                            >
                                <item.icon className={cn(
                                    "w-5 h-5 transition-transform duration-300 group-hover:scale-110",
                                    location.pathname === item.path ? "text-white" : "text-slate-500 group-hover:text-blue-400"
                                )} />
                                <span className="text-sm font-bold tracking-tight">{item.label}</span>
                            </Link>
                        ))}
                    </nav>
                </div>
            </div>

            <div className="mt-auto p-6 space-y-4">
                <div className="p-4 bg-slate-950/50 rounded-3xl border border-slate-800 group hover:border-slate-700 transition-all">
                    <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-2xl bg-gradient-to-br from-slate-800 to-slate-900 flex items-center justify-center border border-slate-700 font-bold text-slate-300">
                            {user.username.charAt(0).toUpperCase()}
                        </div>
                        <div className="flex-1 overflow-hidden">
                            <p className="text-xs font-black text-white truncate uppercase tracking-tight">{user.username}</p>
                            <p className="text-[10px] font-bold text-slate-500 uppercase tracking-widest">Sec-Ops Analyst</p>
                        </div>
                    </div>
                </div>

                <button
                    onClick={handleLogout}
                    className="w-full flex items-center justify-between px-6 py-4 rounded-2xl text-slate-400 hover:text-white hover:bg-red-500/10 hover:border-red-500/20 border border-transparent transition-all group font-bold"
                >
                    <span className="text-sm">Secure Terminal</span>
                    <LogOut className="w-4 h-4 group-hover:translate-x-1 transition-transform" />
                </button>
            </div>
        </aside>
    );
}
