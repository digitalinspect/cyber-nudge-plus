import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Plus, Brain, CheckCircle, Users, Timer, MessageSquare, Award } from 'lucide-react';

const typeIcons = {
  commitment: Award,
  friction: Timer,
  social_proof: Users,
  feedback: MessageSquare,
};

const typeColors = {
  commitment: 'bg-purple-500/20 text-purple-400 border-purple-500/20',
  friction: 'bg-orange-500/20 text-orange-400 border-orange-500/20',
  social_proof: 'bg-blue-500/20 text-blue-400 border-blue-500/20',
  feedback: 'bg-green-500/20 text-green-400 border-green-500/20',
};

export function Nudges() {
  const [campaigns, setCampaigns] = useState([]);
  const [myNudges, setMyNudges] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({
    name: '',
    type: 'commitment',
    title: '',
    message: '',
    trigger_condition: '',
    delivery_channel: 'in-app',
    active: true,
    frequency: 'once',
    target_role: 'all',
  });

  useEffect(() => {
    Promise.all([
      api.get('/nudges/campaigns'),
      api.get('/nudges/my')
    ])
      .then(([camps, nudges]) => {
        setCampaigns(camps);
        setMyNudges(nudges);
        setLoading(false);
      })
      .catch(err => {
        console.error("Failed to fetch nudges", err);
        setLoading(false);
      });
  }, []);

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      await api.post('/nudges/campaigns', form);
      setShowForm(false);
      const updated = await api.get('/nudges/campaigns');
      setCampaigns(updated);
      setForm({ name: '', type: 'commitment', title: '', message: '', trigger_condition: '', delivery_channel: 'in-app', active: true, frequency: 'once', target_role: 'all' });
    } catch (err) {
      alert(err.message);
    }
  };

  const acknowledgeNudge = async (id) => {
    try {
      await api.post(`/nudges/${id}/acknowledge`);
      const updated = await api.get('/nudges/my');
      setMyNudges(updated);
    } catch (err) {
      alert(err.message);
    }
  };

  if (loading) return <Layout title="Cyber Nudges"><div className="p-8">Loading nudges...</div></Layout>;

  return (
    <Layout title="Cyber Nudges">
      {/* My Nudges */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 p-6 mb-6">
        <h3 className="text-lg font-semibold text-slate-100 mb-4 flex items-center gap-2">
          <Brain className="w-5 h-5 text-purple-400" />
          My Nudges
        </h3>
        {myNudges.length === 0 ? (
          <p className="text-sm text-slate-500">No nudges delivered yet.</p>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {myNudges.filter(n => n.status !== 'acknowledged').map((nudge) => (
              <div key={nudge.id} className="bg-slate-950/50 rounded-xl border border-slate-800 p-4 flex items-start justify-between">
                <div>
                  <p className="text-sm font-bold text-white">{nudge.title || 'Nudge'}</p>
                  <p className="text-xs text-slate-500 mt-1">Delivered via {nudge.channel}</p>
                  <p className="text-xs text-slate-400 mt-1">{new Date(nudge.delivered_at).toLocaleString()}</p>
                </div>
                <button
                  onClick={() => acknowledgeNudge(nudge.id)}
                  className="flex items-center gap-1 px-3 py-1.5 bg-green-600/20 text-green-400 hover:bg-green-600/30 rounded-lg text-xs font-bold transition-all"
                >
                  <CheckCircle className="w-3 h-3" />
                  Ack
                </button>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Campaigns */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-slate-100">Nudge Campaigns</h3>
        <button
          onClick={() => setShowForm(!showForm)}
          className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all"
        >
          <Plus className="w-4 h-4" />
          New Campaign
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-slate-900 rounded-xl border border-slate-800 p-6 mb-6 grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Name</label>
            <input required value={form.name} onChange={e => setForm({ ...form, name: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Type</label>
            <select value={form.type} onChange={e => setForm({ ...form, type: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option value="commitment">Commitment</option>
              <option value="friction">Friction</option>
              <option value="social_proof">Social Proof</option>
              <option value="feedback">Feedback</option>
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Title</label>
            <input required value={form.title} onChange={e => setForm({ ...form, title: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Trigger Condition</label>
            <input required value={form.trigger_condition} onChange={e => setForm({ ...form, trigger_condition: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" placeholder="e.g. mfa_not_enabled" />
          </div>
          <div className="md:col-span-2">
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Message</label>
            <textarea required value={form.message} onChange={e => setForm({ ...form, message: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none" rows={2} />
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Delivery Channel</label>
            <select value={form.delivery_channel} onChange={e => setForm({ ...form, delivery_channel: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option>in-app</option>
              <option>email</option>
              <option>slack</option>
            </select>
          </div>
          <div>
            <label className="block text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Frequency</label>
            <select value={form.frequency} onChange={e => setForm({ ...form, frequency: e.target.value })} className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none">
              <option>once</option>
              <option>daily</option>
              <option>weekly</option>
            </select>
          </div>
          <div className="md:col-span-2 flex justify-end gap-3">
            <button type="button" onClick={() => setShowForm(false)} className="px-4 py-2 rounded-xl text-sm font-bold text-slate-400 hover:text-white transition-colors">Cancel</button>
            <button type="submit" className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-bold transition-all">Create Campaign</button>
          </div>
        </form>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {campaigns.map((camp) => {
          const Icon = typeIcons[camp.type] || Brain;
          return (
            <div key={camp.id} className="bg-slate-900 rounded-xl border border-slate-800 p-5 hover:border-slate-700 transition-colors">
              <div className="flex items-start justify-between mb-3">
                <div className="flex items-center gap-3">
                  <div className={cn("p-2 rounded-lg border", typeColors[camp.type])}>
                    <Icon className="w-4 h-4" />
                  </div>
                  <div>
                    <p className="text-sm font-bold text-white">{camp.name}</p>
                    <p className="text-[10px] text-slate-500 uppercase tracking-wider">{camp.type.replace('_', ' ')}</p>
                  </div>
                </div>
                <span className={cn("text-[10px] font-bold px-2 py-1 rounded uppercase", camp.active ? 'bg-green-500/10 text-green-400' : 'bg-slate-700 text-slate-400')}>
                  {camp.active ? 'Active' : 'Inactive'}
                </span>
              </div>
              <p className="text-sm text-slate-300 font-medium mb-1">{camp.title}</p>
              <p className="text-xs text-slate-500 mb-3">{camp.message}</p>
              <div className="flex items-center gap-3 text-[10px] text-slate-500">
                <span className="px-2 py-1 bg-slate-950 rounded">{camp.delivery_channel}</span>
                <span className="px-2 py-1 bg-slate-950 rounded">{camp.frequency}</span>
                <span className="px-2 py-1 bg-slate-950 rounded">trigger: {camp.trigger_condition}</span>
              </div>
            </div>
          );
        })}
      </div>
    </Layout>
  );
}
