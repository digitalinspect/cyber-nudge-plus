import React from 'react';
import { Sidebar } from './Sidebar';
import { Navbar } from './Navbar';

export function Layout({ children, title }) {
    return (
        <div className="flex h-screen bg-slate-950 text-slate-200 overflow-hidden">
            <Sidebar />
            <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
                <Navbar title={title} />
                <main className="flex-1 overflow-y-auto p-8 ml-76 bg-slate-950/50">
                    {children}
                </main>
            </div>
        </div>
    );
}
