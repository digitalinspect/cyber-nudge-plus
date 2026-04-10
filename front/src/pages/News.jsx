import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { ExternalLink, Calendar, Search } from 'lucide-react';
import { api } from '../lib/api';

export function News() {
    const [news, setNews] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        api.get('/news')
            .then(data => {
                setNews(data);
                setLoading(false);
            })
            .catch(err => {
                console.error("Failed to fetch news:", err);
                setLoading(false);
            });
    }, []);

    return (
        <Layout title="Cyber Threat Intelligence">
            <div className="mb-6 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
                <p className="text-slate-400 text-sm font-medium tracking-tight">Real-time security updates and threat alerts from across the globe.</p>
                <div className="relative">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
                    <input type="text" placeholder="Search news..." className="pl-10 pr-4 py-2.5 bg-slate-900 border border-slate-800 rounded-xl text-sm w-64 focus:outline-none focus:ring-2 focus:ring-blue-500/50 text-slate-200" />
                </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                {loading ? (
                    <div className="col-span-2 text-center py-20 text-slate-500 font-medium">Loading latest intelligence...</div>
                ) : news.map((item, i) => (
                    <div key={i} className="bg-slate-900 p-6 rounded-xl border border-slate-800 shadow-sm hover:border-slate-700 transition-all group flex flex-col">
                        <div className="flex justify-between items-start mb-4">
                            <span className="text-[10px] font-bold text-blue-400 bg-blue-500/10 px-2 py-1 rounded-full uppercase tracking-widest">{item.source}</span>
                            <div className="flex items-center gap-1.5 text-slate-500 text-xs font-bold uppercase tracking-tighter">
                                <Calendar className="w-3.5 h-3.5" />
                                {new Date(item.published_at).toLocaleDateString()}
                            </div>
                        </div>
                        <h3 className="text-lg font-bold text-slate-100 mb-3 leading-snug group-hover:text-blue-400 transition-colors">
                            {item.title}
                        </h3>
                        <p className="text-slate-400 text-sm mb-6 line-clamp-3 leading-relaxed flex-grow font-medium">
                            {item.description}
                        </p>
                        <a
                            href={item.link}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-2 text-sm font-bold text-blue-400 hover:text-blue-300 transition-colors group/link"
                        >
                            Read full report
                            <ExternalLink className="w-4 h-4 group-hover/link:translate-x-0.5 group-hover/link:-translate-y-0.5 transition-transform" />
                        </a>
                    </div>
                ))}
            </div>
        </Layout>
    );
}
