import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { FileText, Download, RefreshCw, CheckCircle, AlertTriangle, BarChart3, Shield, Users, Target } from 'lucide-react';

const reportTypes = [
  { key: 'compliance', label: 'Compliance & Governance', icon: Shield, color: 'bg-blue-500/20 text-blue-400' },
  { key: 'risk', label: 'Risk Assessment', icon: Target, color: 'bg-orange-500/20 text-orange-400' },
  { key: 'behavior', label: 'User Behavior Analytics', icon: Users, color: 'bg-purple-500/20 text-purple-400' },
  { key: 'executive', label: 'Executive Summary', icon: BarChart3, color: 'bg-green-500/20 text-green-400' },
];

export function Reports() {
  const [report, setReport] = useState(null);
  const [type, setType] = useState('compliance');
  const [loading, setLoading] = useState(false);

  const fetchReport = async (t) => {
    setLoading(true);
    try {
      const data = await api.get(`/reports/generate?type=${t}`);
      setReport(data);
      setType(t);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchReport('compliance');
  }, []);

  const downloadJSON = () => {
    const blob = new Blob([JSON.stringify(report, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${type}-report.json`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <Layout title="Reports & Analytics">
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        {reportTypes.map((rt) => (
          <button
            key={rt.key}
            onClick={() => fetchReport(rt.key)}
            className={cn(
              "p-4 rounded-xl border text-left transition-all flex items-center gap-3",
              type === rt.key ? "border-blue-500 bg-slate-800" : "border-slate-800 bg-slate-900 hover:border-slate-700"
            )}
          >
            <div className={cn("p-2 rounded-lg", rt.color)}>
              <rt.icon className="w-5 h-5" />
            </div>
            <span className="text-sm font-bold text-slate-200">{rt.label}</span>
          </button>
        ))}
      </div>

      {loading ? (
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-12 text-center">
          <RefreshCw className="w-8 h-8 text-blue-400 mx-auto mb-3 animate-spin" />
          <p className="text-slate-400">Generating report...</p>
        </div>
      ) : report ? (
        <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden">
          <div className="p-6 border-b border-slate-800 flex items-center justify-between">
            <div>
              <h3 className="text-lg font-semibold text-slate-100">{report.report_type}</h3>
              <p className="text-xs text-slate-500">Generated at {new Date(report.generated_at).toLocaleString()}</p>
            </div>
            <button
              onClick={downloadJSON}
              className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all"
            >
              <Download className="w-4 h-4" />
              Export JSON
            </button>
          </div>

          <div className="p-6">
            {type === 'compliance' && (
              <div className="space-y-6">
                <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">NIST Score</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.nist_compliance?.overall_score}%</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Total Gaps</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.gap_analysis?.total_gaps}</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Open Incidents</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.open_incidents}</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Active Policies</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.active_policies}</p>
                  </div>
                </div>
                <div>
                  <h4 className="text-sm font-bold text-slate-300 mb-3">Framework Readiness</h4>
                  <div className="space-y-3">
                    {report.framework_scores?.map((fw) => (
                      <div key={fw.framework} className="flex items-center gap-4">
                        <span className="text-sm text-slate-400 w-32">{fw.framework}</span>
                        <div className="flex-1 h-2 bg-slate-800 rounded-full overflow-hidden">
                          <div
                            className={cn("h-full rounded-full", parseFloat(fw.score) >= 80 ? 'bg-green-500' : parseFloat(fw.score) >= 60 ? 'bg-yellow-500' : 'bg-red-500')}
                            style={{ width: `${Math.min(parseFloat(fw.score), 100)}%` }}
                          />
                        </div>
                        <span className="text-sm font-bold text-slate-200 w-16 text-right">{fw.score}%</span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            )}

            {type === 'risk' && (
              <div className="space-y-6">
                <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                  {['critical', 'high', 'medium', 'low'].map((lvl) => (
                    <div key={lvl} className="bg-slate-950/50 rounded-xl border border-slate-800 p-4 text-center">
                      <p className="text-xs text-slate-500 uppercase font-bold">{lvl}</p>
                      <p className={cn("text-2xl font-bold mt-1",
                        lvl === 'critical' ? 'text-red-400' : lvl === 'high' ? 'text-orange-400' : lvl === 'medium' ? 'text-yellow-400' : 'text-green-400'
                      )}>
                        {report.risk_distribution?.[lvl] || 0}
                      </p>
                    </div>
                  ))}
                </div>
                <div>
                  <h4 className="text-sm font-bold text-slate-300 mb-3">Top Assessments</h4>
                  <div className="space-y-2">
                    {report.assessments?.slice(0, 5).map((a) => (
                      <div key={a.id} className="flex items-center justify-between p-3 bg-slate-950/50 rounded-lg border border-slate-800">
                        <span className="text-sm text-slate-300">{a.title}</span>
                        <span className={cn("text-xs font-bold px-2 py-1 rounded uppercase",
                          a.risk_level === 'Critical' ? 'bg-red-500/10 text-red-400' : a.risk_level === 'High' ? 'bg-orange-500/10 text-orange-400' : a.risk_level === 'Medium' ? 'bg-yellow-500/10 text-yellow-400' : 'bg-green-500/10 text-green-400'
                        )}>
                          {a.risk_level}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            )}

            {type === 'behavior' && (
              <div className="space-y-6">
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Average Score</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.average_score}</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Best Performer</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.best_performer || '—'}</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">At-Risk Users</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.at_risk_users?.length || 0}</p>
                  </div>
                </div>
              </div>
            )}

            {type === 'executive' && (
              <div className="space-y-6">
                <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Overall Risk</p>
                    <p className={cn("text-2xl font-bold mt-1",
                      report.overall_risk === 'Critical' ? 'text-red-400' : report.overall_risk === 'High' ? 'text-orange-400' : report.overall_risk === 'Medium' ? 'text-yellow-400' : 'text-green-400'
                    )}>
                      {report.overall_risk}
                    </p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Compliance</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.compliance_score}%</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Open Incidents</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.open_incidents}</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-4">
                    <p className="text-xs text-slate-500 uppercase font-bold">Avg Behavior</p>
                    <p className="text-2xl font-bold text-white mt-1">{report.avg_behavior_score}</p>
                  </div>
                </div>
                <p className="text-sm text-slate-400">
                  This report combines compliance, risk, and behavior data into a single executive overview.
                </p>
              </div>
            )}
          </div>
        </div>
      ) : null}
    </Layout>
  );
}
