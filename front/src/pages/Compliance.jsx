import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { FileCheck, Activity, AlertCircle, CheckCircle, ShieldAlert } from 'lucide-react';

export function Compliance() {
    const [frameworkScores, setFrameworkScores] = useState([]);
    const [gapAnalysis, setGapAnalysis] = useState(null);
    const [nistCompliance, setNistCompliance] = useState(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        Promise.all([
            api.get('/frameworks/scores'),
            api.get('/frameworks/gap-analysis'),
            api.get('/nist/compliance')
        ])
            .then(([fw, gaps, nist]) => {
                setFrameworkScores(fw);
                setGapAnalysis(gaps);
                setNistCompliance(nist);
                setLoading(false);
            })
            .catch(err => {
                console.error("Failed to fetch compliance data", err);
                setLoading(false);
            });
    }, []);

    const getScoreMeta = (scoreStr) => {
        const score = parseFloat(scoreStr);
        if (score >= 80) return { status: 'Compliant', color: 'text-green-400', bar: 'bg-green-500', bg: 'bg-green-500/10' };
        if (score >= 60) return { status: 'In Review', color: 'text-yellow-400', bar: 'bg-yellow-500', bg: 'bg-yellow-500/10' };
        return { status: 'Major Gaps', color: 'text-red-400', bar: 'bg-red-500', bg: 'bg-red-500/10' };
    };

    if (loading) return <Layout title="Compliance & Governance"><div className="p-8">Loading compliance data...</div></Layout>;

    const nistScore = parseFloat(nistCompliance?.overall_score || 0);
    const overallScore = nistScore;

    return (
        <Layout title="Compliance & Governance">
            {/* Overall Score Hero */}
            <div className="mb-8 p-8 bg-gradient-to-br from-blue-700 to-indigo-900 rounded-2xl text-white shadow-xl shadow-blue-900/20 border border-blue-500/20">
                <div className="max-w-xl">
                    <h3 className="text-2xl font-bold mb-2">Overall Compliance Score: {overallScore.toFixed(1)}%</h3>
                    <p className="text-blue-100/80 text-sm mb-8 leading-relaxed">
                        Your weighted average across all security frameworks. <span className="text-white font-bold underline decoration-blue-400/50 underline-offset-4">{gapAnalysis?.total_gaps || 0} controls</span> require immediate attention to maintain certifications and minimize regulatory risk.
                    </p>
                    <div className="h-2.5 bg-white/10 rounded-full overflow-hidden w-full backdrop-blur-sm">
                        <div className="h-full bg-white rounded-full transition-all duration-1000" style={{ width: `${Math.min(overallScore, 100)}%` }}></div>
                    </div>
                </div>
            </div>

            {/* Framework Cards */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
                {frameworkScores.map((fw, i) => {
                    const meta = getScoreMeta(fw.score);
                    return (
                        <div key={i} className="bg-slate-900 p-6 rounded-xl border border-slate-800 shadow-sm hover:border-slate-700 transition-colors group">
                            <div className="flex justify-between items-start mb-6">
                                <div>
                                    <h4 className="text-lg font-bold text-slate-100 group-hover:text-white transition-colors">{fw.framework}</h4>
                                    <p className="text-[10px] text-slate-500 font-bold uppercase tracking-widest mt-1">{meta.status}</p>
                                </div>
                                <div className={cn("p-2.5 rounded-xl transition-colors", meta.bg)}>
                                    <FileCheck className={cn("w-6 h-6", meta.color)} />
                                </div>
                            </div>

                            <div className="flex items-center gap-6">
                                <div className="flex-1">
                                    <div className="flex justify-between items-center mb-2">
                                        <span className="text-[10px] font-bold text-slate-500 uppercase tracking-wider">Readiness</span>
                                        <span className={cn("text-xs font-black", meta.color)}>{fw.score}%</span>
                                    </div>
                                    <div className="h-1.5 bg-slate-800 rounded-full overflow-hidden">
                                        <div
                                            className={cn("h-full rounded-full transition-all duration-1000", meta.bar)}
                                            style={{ width: `${Math.min(parseFloat(fw.score), 100)}%` }}
                                        ></div>
                                    </div>
                                </div>
                                <div className="text-right min-w-[60px]">
                                    <p className="text-xs text-slate-500">Gaps</p>
                                    <p className={cn("text-sm font-bold", fw.gaps > 0 ? 'text-red-400' : 'text-green-400')}>{fw.gaps}</p>
                                </div>
                            </div>
                        </div>
                    );
                })}

                {/* NIST CSF Card */}
                <div className="bg-slate-900 p-6 rounded-xl border border-slate-800 shadow-sm hover:border-slate-700 transition-colors group">
                    <div className="flex justify-between items-start mb-6">
                        <div>
                            <h4 className="text-lg font-bold text-slate-100 group-hover:text-white transition-colors">NIST CSF 2.0</h4>
                            <p className="text-[10px] text-slate-500 font-bold uppercase tracking-widest mt-1">
                                {nistScore >= 80 ? 'Compliant' : nistScore >= 60 ? 'In Review' : 'Major Gaps'}
                            </p>
                        </div>
                        <div className={cn("p-2.5 rounded-xl transition-colors", nistScore >= 80 ? 'bg-green-500/10' : nistScore >= 60 ? 'bg-yellow-500/10' : 'bg-red-500/10')}>
                            <Activity className={cn("w-6 h-6", nistScore >= 80 ? 'text-green-400' : nistScore >= 60 ? 'text-yellow-400' : 'text-red-400')} />
                        </div>
                    </div>
                    <div className="flex items-center gap-6">
                        <div className="flex-1">
                            <div className="flex justify-between items-center mb-2">
                                <span className="text-[10px] font-bold text-slate-500 uppercase tracking-wider">Readiness</span>
                                <span className={cn("text-xs font-black", nistScore >= 80 ? 'text-green-400' : nistScore >= 60 ? 'text-yellow-400' : 'text-red-400')}>
                                    {nistScore.toFixed(1)}%
                                </span>
                            </div>
                            <div className="h-1.5 bg-slate-800 rounded-full overflow-hidden">
                                <div
                                    className={cn("h-full rounded-full transition-all duration-1000", nistScore >= 80 ? 'bg-green-500' : nistScore >= 60 ? 'bg-yellow-500' : 'bg-red-500')}
                                    style={{ width: `${Math.min(nistScore, 100)}%` }}
                                ></div>
                            </div>
                        </div>
                        <div className="text-right min-w-[60px]">
                            <p className="text-xs text-slate-500">Controls</p>
                            <p className="text-sm font-bold text-slate-200">{nistCompliance?.total_controls || 0}</p>
                        </div>
                    </div>
                </div>
            </div>

            {/* Gap Analysis */}
            <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden">
                <div className="p-6 border-b border-slate-800 flex items-center justify-between">
                    <h3 className="text-lg font-semibold text-slate-100 flex items-center gap-2">
                        <ShieldAlert className="w-5 h-5 text-red-400" />
                        Gap Analysis
                    </h3>
                    <span className="text-xs font-bold text-slate-500 uppercase tracking-wider">
                        {gapAnalysis?.total_gaps || 0} gaps identified
                    </span>
                </div>
                <div className="max-h-96 overflow-y-auto">
                    {gapAnalysis?.gaps?.length === 0 ? (
                        <div className="p-8 text-center">
                            <CheckCircle className="w-10 h-10 text-green-400 mx-auto mb-3" />
                            <p className="text-sm text-slate-300 font-medium">No significant gaps found!</p>
                            <p className="text-xs text-slate-500 mt-1">Your controls are well implemented.</p>
                        </div>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="bg-slate-900/80 text-xs font-bold text-slate-500 uppercase tracking-wider sticky top-0">
                                <tr>
                                    <th className="px-4 py-3">Control</th>
                                    <th className="px-4 py-3">Status</th>
                                    <th className="px-4 py-3">Maturity</th>
                                    <th className="px-4 py-3">Mapped Frameworks</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800">
                                {gapAnalysis?.gaps?.map((gap, idx) => (
                                    <tr key={idx} className="hover:bg-slate-800/50">
                                        <td className="px-4 py-3">
                                            <p className="text-slate-200 font-medium">{gap.control_code}</p>
                                            <p className="text-xs text-slate-500">{gap.control_name}</p>
                                        </td>
                                        <td className="px-4 py-3">
                                            <span className={cn(
                                                "text-[10px] font-bold px-2 py-1 rounded uppercase",
                                                gap.status === 'Implemented' ? 'bg-green-500/10 text-green-400' :
                                                gap.status === 'Partially Implemented' ? 'bg-yellow-500/10 text-yellow-400' :
                                                'bg-red-500/10 text-red-400'
                                            )}>
                                                {gap.status}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3">
                                            <div className="flex items-center gap-2">
                                                <div className="w-16 h-1.5 bg-slate-800 rounded-full overflow-hidden">
                                                    <div
                                                        className={cn("h-full rounded-full", gap.maturity >= 4 ? 'bg-green-500' : gap.maturity >= 2 ? 'bg-yellow-500' : 'bg-red-500')}
                                                        style={{ width: `${(gap.maturity / 5) * 100}%` }}
                                                    />
                                                </div>
                                                <span className="text-xs text-slate-500">{gap.maturity}/5</span>
                                            </div>
                                        </td>
                                        <td className="px-4 py-3">
                                            <div className="flex flex-wrap gap-1">
                                                {gap.frameworks?.length > 0 ? gap.frameworks.map((fw, fidx) => (
                                                    <span key={fidx} className="text-[10px] px-2 py-1 rounded bg-slate-800 text-slate-400 border border-slate-700">{fw}</span>
                                                )) : (
                                                    <span className="text-xs text-slate-600">None mapped</span>
                                                )}
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            </div>
        </Layout>
    );
}
