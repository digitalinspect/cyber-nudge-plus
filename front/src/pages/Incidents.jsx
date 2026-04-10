import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Plus, AlertTriangle, ShieldCheck } from 'lucide-react';

export function Incidents() {
  const [incidents, setIncidents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({
    title: '',
    description: '',
    severity: 'Medium',
    status: 'Open',
    category: 'Phishing',
    detected_at: new Date().toISOString().slice(0, 16),
  });

  useEffect(() => {
    api.get('/incidents')
      .then(data => {
        setIncidents(data);
        setLoading(false);
      })
      .catch(err => {
        console.error("Failed to fetch incidents", err);
        setLoading(false);
      });
  }, []);

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      await api.post('/incidents', form);
      setShowForm(false);
      const updated = await api.get('/incidents');
      setIncidents(updated);
      setForm({ title: '', description: '', severity: 'Medium', status: 'Open', category: 'Phishing', detected_at: new Date().toISOString().slice(0, 16) });
    } catch (err) {
      alert(err.message);
    }
  };

  const severityColor = (s) => {
    switch (s) {
      case 'Critical': return 'bg-red-500/20 text-red-400 border-red-500/20';
      case 'High': return 'bg-orange-500/20 text-orange-400 border-orange-500/20';
      case 'Medium': return 'bg-yellow-500/20 text-yellow-400 border-yellow-500/20';
      default: return 'bg-green-500/20 text-green-400 border-green-500/20';
    }
  };

  if (loading) return <Layout title="Incidents"><div className="p-8">Loading incidents...</div></Layout>;

  const openCount = incidents.filter(i => i.status === 'Open' || i.status === 'Investigating').length;
  const resolvedCount = incidents.filter(i => i.status === 'Resolved' || i.status === 'Closed').length;

  return (
    <Layout title="Incident Management">
      {/* Stats */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Total Incidents</p>
          <h3 className="text-3xl font-bold text-white">{incidents.length}</h3>
        </div>
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Open / Investigating</p>
          <div className="flex items-center gap-2">
            <AlertTriangle className="w-5 h-5 text-yellow-400" />
            <h3 className="text-2xl font-bold text-white">{openCount}</h3>
          </div>
        </div>
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Resolved / Closed</p>
          <div className="flex items-center gap-2">
            <ShieldCheck className="w-5 h-5 text-green-400" />
            <h3 className="text-2xl font-bold text-white">{resolvedCount}</h3>
          </div>
        </div>
      </div>

      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-slate-100">Incident Registry</h3>
        <button
          onClick={() => setShowForm(!showForm)}
          className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all"
        >
          <Plus className="w-4 h-4" />
          Report Incident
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
            <textarea required value={form.description} onChange={e => setForm({ ...form, description: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" rows={2} />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Category</label>
            <select value={form.category} onChange={e => setForm({ ...form, category: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option>Phishing</option>
              <option>Malware</option>
              <option>Data Breach</option>
              <option>Insider Threat</option>
              <option>DDoS</option>
              <option>Other</option>
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Severity</label>
            <select value={form.severity} onChange={e => setForm({ ...form, severity: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option>Critical</option>
              <option>High</option>
              <option>Medium</option>
              <option>Low</option>
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Status</label>
            <select value={form.status} onChange={e => setForm({ ...form, status: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option>Open</option>
              <option>Investigating</option>
              <option>Contained</option>
              <option>Resolved</option>
              <option>Closed</option>
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Detected At</label>
            <input type="datetime-local" required value={form.detected_at} onChange={e => setForm({ ...form, detected_at: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div className="md:col-span-2 flex justify-end gap-3">
            <button type="button" onClick={() => setShowForm(false)} className="px-4 py-2 rounded-xl text-sm font-bold text-slate-400 hover:text-white transition-colors">Cancel</button>
            <button type="submit" className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all">Report Incident</button>
          </div>
        </form>
      )}

      {/* List */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-900/80 text-xs font-bold text-slate-500 uppercase tracking-wider">
            <tr>
              <th className="px-4 py-3">Title</th>
              <th className="px-4 py-3">Category</th>
              <th className="px-4 py-3">Severity</th>
              <th className="px-4 py-3">Status</th>
              <th className="px-4 py-3">Detected</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800">
            {incidents.map((inc) => (
              <tr key={inc.id} className="hover:bg-slate-800/50">
                <td className="px-4 py-3 text-slate-200 font-medium">{inc.title}</td>
                <td className="px-4 py-3 text-slate-400">{inc.category}</td>
                <td className="px-4 py-3">
                  <span className={cn("text-[10px] font-bold px-2 py-1 rounded uppercase border", severityColor(inc.severity))}>
                    {inc.severity}
                  </span>
                </td>
                <td className="px-4 py-3">
                  <span className={cn(
                    "text-[10px] font-bold px-2 py-1 rounded uppercase",
                    inc.status === 'Open' ? 'bg-red-500/10 text-red-400' :
                    inc.status === 'Investigating' ? 'bg-yellow-500/10 text-yellow-400' :
                    inc.status === 'Contained' ? 'bg-blue-500/10 text-blue-400' :
                    'bg-green-500/10 text-green-400'
                  )}>
                    {inc.status}
                  </span>
                </td>
                <td className="px-4 py-3 text-slate-500">{new Date(inc.detected_at).toLocaleString()}</td>
              </tr>
            ))}
            {incidents.length === 0 && (
              <tr>
                <td colSpan={5} className="px-4 py-8 text-center text-slate-500 text-sm">No incidents reported.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </Layout>
  );
}
