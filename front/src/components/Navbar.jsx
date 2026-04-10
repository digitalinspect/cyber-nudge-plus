import React from 'react';
import { Bell, Search, User } from 'lucide-react';

export function Navbar({ title }) {
    return (
        <header className="h-16 border-b border-slate-800 bg-slate-900/50 backdrop-blur-md flex items-center justify-between px-8 sticky top-0 z-10">
            <h2 className="text-xl font-semibold text-slate-100">{title}</h2>

            <div className="flex items-center gap-4">
                <div className="relative">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
                    <input
                        type="text"
                        placeholder="Search..."
                        className="pl-10 pr-4 py-2 bg-slate-800/50 border border-slate-700/50 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/50 w-64 text-slate-200 placeholder:text-slate-600"
                    />
                </div>

                <button className="p-2 text-slate-400 hover:bg-slate-800 rounded-lg relative transition-colors">
                    <Bell className="w-5 h-5" />
                    <span className="absolute top-2 right-2 w-2 h-2 bg-blue-500 rounded-full border-2 border-slate-900"></span>
                </button>

                <div className="flex items-center gap-3 pl-4 border-l border-slate-800">
                    <div className="text-right">
                        <p className="text-sm font-medium text-slate-200">Admin User</p>
                        <p className="text-xs text-slate-500 font-medium">Security Analyst</p>
                    </div>
                    <div className="w-10 h-10 bg-slate-800 rounded-full flex items-center justify-center text-slate-300 font-bold border border-slate-700 hover:border-blue-500/50 transition-colors">
                        <User className="w-6 h-6" />
                    </div>
                </div>
            </div>
        </header>
    );
}
