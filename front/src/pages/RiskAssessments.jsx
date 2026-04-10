import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Plus, Target, AlertTriangle } from 'lucide-react';

export function RiskAssessments() {
  const [assessments, setAssessments] = useState([]);
  const [assets, setAssets] = useState([]);
  const [heatMap, setHeatMap] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({
    title: '',
    description: '',
    asset_id: '',
    threat: '',
    vulnerability: '',
    likelihood: 3,
    impact: 3,
    mitigation_plan: '',
    status: 'Open'
  });

  useEffect(() => {
    Promise.all([
      api.get('/risk-assessments'),
      api.get('/assets'),
      api.get('/dashboard/heatmap')
    ])
      .then(([a, ast, hm]) => {
        setAssessments(a || []);
        setAssets(ast || []);
        setHeatMap(hm || []);
        setLoading(false);
      })
      .catch(err => {
        console.error("Failed to fetch assessments", err);
        setAssessments([]);
        setAssets([]);
        setHeatMap([]);
        setLoading(false);
      });
  }, []);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const payload = {
      ...form,
      asset_id: form.asset_id ? parseInt(form.asset_id) : null,
      likelihood: parseInt(form.likelihood),
      impact: parseInt(form.impact),
    };
    try {
      await api.post('/risk-assessments', payload);
      setShowForm(false);
      const updated = await api.get('/risk-assessments');
      setAssessments(updated || []);
      const updatedHm = await api.get('/dashboard/heatmap');
      setHeatMap(updatedHm || []);
      setForm({ title: '', description: '', asset_id: '', threat: '', vulnerability: '', likelihood: 3, impact: 3, mitigation_plan: '', status: 'Open' });
    } catch (err) {
      alert(err.message);
    }
  };

  const getRiskColor = (level) => {
    switch (level) {
      case 'Critical': return 'bg-red-500/20 text-red-400 border-red-500/20';
      case 'High': return 'bg-orange-500/20 text-orange-400 border-orange-500/20';
      case 'Medium': return 'bg-yellow-500/20 text-yellow-400 border-yellow-500/20';
      default: return 'bg-green-500/20 text-green-400 border-green-500/20';
    }
  };

  if (loading) return <Layout title="Risk Assessments"><div className="p-8">Loading...</div></Layout>;

  return (
    <Layout title="Risk Assessments">
      {/* Heat Map */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 p-6 mb-6">
        <h3 className="text-lg font-semibold text-slate-100 mb-4 flex items-center gap-2">
          <Target className="w-5 h-5 text-blue-400" />
          Risk Heat Map
        </h3>
        <div className="relative h-80 bg-slate-950/50 rounded-xl border border-slate-800 overflow-hidden">
          {/* Grid lines */}
          <div className="absolute inset-0 grid grid-cols-5 grid-rows-5">
            {Array.from({ length: 25 }).map((_, i) => (
              <div key={i} className="border border-slate-800/50" />
            ))}
          </div>
          {/* Axis labels */}
          <div className="absolute left-2 top-1/2 -translate-y-1/2 -rotate-90 text-[10px] font-bold text-slate-500 uppercase tracking-wider">Impact →</div>
          <div className="absolute bottom-2 left-1/2 -translate-x-1/2 text-[10px] font-bold text-slate-500 uppercase tracking-wider">Likelihood →</div>
          {/* Dots */}
          {heatMap?.map((item) => {
            const left = ((item.likelihood - 0.5) / 5) * 100;
            const bottom = ((item.impact - 0.5) / 5) * 100;
            return (
              <div
                key={item.id}
                className={cn(
                  "absolute w-4 h-4 rounded-full border-2 -translate-x-1/2 -translate-y-1/2 shadow-lg cursor-pointer hover:scale-125 transition-transform",
                  item.risk_level === 'Critical' ? 'bg-red-500 border-red-300' :
                  item.risk_level === 'High' ? 'bg-orange-500 border-orange-300' :
                  item.risk_level === 'Medium' ? 'bg-yellow-500 border-yellow-300' :
                  'bg-green-500 border-green-300'
                )}
                style={{ left: `${left}%`, bottom: `${bottom}%` }}
                title={`${item.title} (Score: ${item.risk_score})`}
              />
            );
          })}
        </div>
      </div>

      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-slate-100">Assessment Registry</h3>
        <button
          onClick={() => setShowForm(!showForm)}
          className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all"
        >
          <Plus className="w-4 h-4" />
          New Assessment
        </button>
      </div>

      {/* Form */}
      {showForm && (
        <form onSubmit={handleSubmit} className="bg-slate-900 rounded-xl border border-slate-800 p-6 mb-6 grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="md:col-span-2">
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Title</label>
            <input required value={form.title} onChange={e => setForm({ ...form, title: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div className="md:col-span-2">
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Description</label>
            <textarea value={form.description} onChange={e => setForm({ ...form, description: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" rows={2} />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Asset</label>
            <select value={form.asset_id} onChange={e => setForm({ ...form, asset_id: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option value="">Select asset...</option>
              {assets?.map(a => <option key={a.id} value={a.id}>{a.name}</option>)}
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Status</label>
            <select value={form.status} onChange={e => setForm({ ...form, status: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option>Open</option>
              <option>Mitigated</option>
              <option>Accepted</option>
              <option>Transferred</option>
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Threat</label>
            <input required value={form.threat} onChange={e => setForm({ ...form, threat: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Vulnerability</label>
            <input required value={form.vulnerability} onChange={e => setForm({ ...form, vulnerability: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Likelihood (1-5)</label>
            <input type="number" min={1} max={5} required value={form.likelihood} onChange={e => setForm({ ...form, likelihood: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Impact (1-5)</label>
            <input type="number" min={1} max={5} required value={form.impact} onChange={e => setForm({ ...form, impact: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div className="md:col-span-2">
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Mitigation Plan</label>
            <textarea value={form.mitigation_plan} onChange={e => setForm({ ...form, mitigation_plan: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" rows={2} />
          </div>
          <div className="md:col-span-2 flex justify-end gap-3">
            <button type="button" onClick={() => setShowForm(false)} className="px-4 py-2 rounded-xl text-sm font-bold text-slate-400 hover:text-white transition-colors">Cancel</button>
            <button type="submit" className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all">Save Assessment</button>
          </div>
        </form>
      )}

      {/* List */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-900/80 text-xs font-bold text-slate-500 uppercase tracking-wider">
            <tr>
              <th className="px-4 py-3">Title</th>
              <th className="px-4 py-3">Asset</th>
              <th className="px-4 py-3">Threat</th>
              <th className="px-4 py-3">Score</th>
              <th className="px-4 py-3">Level</th>
              <th className="px-4 py-3">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800">
            {assessments?.map((a) => (
              <tr key={a.id} className="hover:bg-slate-800/50">
                <td className="px-4 py-3 text-slate-200 font-medium">{a.title}</td>
                <td className="px-4 py-3 text-slate-400">{a.asset?.name || '—'}</td>
                <td className="px-4 py-3 text-slate-400">{a.threat}</td>
                <td className="px-4 py-3 text-white font-bold">{a.risk_score}</td>
                <td className="px-4 py-3">
                  <span className={cn("text-[10px] font-bold px-2 py-1 rounded uppercase border", getRiskColor(a.risk_level))}>
                    {a.risk_level}
                  </span>
                </td>
                <td className="px-4 py-3">
                  <span className={cn(
                    "text-[10px] font-bold px-2 py-1 rounded uppercase",
                    a.status === 'Open' ? 'bg-red-500/10 text-red-400' :
                    a.status === 'Mitigated' ? 'bg-green-500/10 text-green-400' :
                    'bg-yellow-500/10 text-yellow-400'
                  )}>
                    {a.status}
                  </span>
                </td>
              </tr>
            ))}
            {(!assessments || assessments.length === 0) && (
              <tr>
                <td colSpan={6} className="px-4 py-8 text-center text-slate-500 text-sm">No risk assessments found.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </Layout>
  );
}
