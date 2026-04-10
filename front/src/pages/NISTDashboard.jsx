import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Shield, CheckCircle, Clock, AlertCircle, ChevronDown, ChevronUp } from 'lucide-react';

const functionColors = {
  GOVERN: 'bg-purple-500/20 text-purple-400 border-purple-500/20',
  IDENTIFY: 'bg-blue-500/20 text-blue-400 border-blue-500/20',
  PROTECT: 'bg-green-500/20 text-green-400 border-green-500/20',
  DETECT: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/20',
  RESPOND: 'bg-orange-500/20 text-orange-400 border-orange-500/20',
  RECOVER: 'bg-pink-500/20 text-pink-400 border-pink-500/20',
};

export function NISTDashboard() {
  const [categories, setCategories] = useState([]);
  const [compliance, setCompliance] = useState(null);
  const [functionScores, setFunctionScores] = useState([]);
  const [loading, setLoading] = useState(true);
  const [expanded, setExpanded] = useState({});
  const [selectedFunction, setSelectedFunction] = useState('ALL');

  useEffect(() => {
    Promise.all([
      api.get('/nist/categories'),
      api.get('/nist/compliance'),
      api.get('/nist/functions/scores')
    ])
      .then(([cats, comp, scores]) => {
        setCategories(cats);
        setCompliance(comp);
        setFunctionScores(scores);
        setLoading(false);
      })
      .catch(err => {
        console.error("Failed to fetch NIST data", err);
        setLoading(false);
      });
  }, []);

  const toggleExpand = (id) => {
    setExpanded(prev => ({ ...prev, [id]: !prev[id] }));
  };

  const filteredCategories = selectedFunction === 'ALL'
    ? categories
    : categories.filter(c => c.function === selectedFunction);

  if (loading) return <Layout title="NIST CSF 2.0"><div className="p-8">Loading NIST Framework...</div></Layout>;

  return (
    <Layout title="NIST CSF 2.0 Framework">
      {/* Compliance Overview */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Compliance Score</p>
          <div className="flex items-baseline gap-2">
            <h3 className="text-3xl font-bold text-white">{compliance?.overall_score}%</h3>
          </div>
        </div>
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Implemented</p>
          <div className="flex items-center gap-2">
            <CheckCircle className="w-5 h-5 text-green-400" />
            <h3 className="text-2xl font-bold text-white">{compliance?.implemented}</h3>
          </div>
        </div>
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Partial</p>
          <div className="flex items-center gap-2">
            <Clock className="w-5 h-5 text-yellow-400" />
            <h3 className="text-2xl font-bold text-white">{compliance?.partial}</h3>
          </div>
        </div>
        <div className="bg-slate-900 p-5 rounded-xl border border-slate-800">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-1">Not Started</p>
          <div className="flex items-center gap-2">
            <AlertCircle className="w-5 h-5 text-red-400" />
            <h3 className="text-2xl font-bold text-white">{compliance?.not_started}</h3>
          </div>
        </div>
      </div>

      {/* Function Scores */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 p-6 mb-6">
        <h3 className="text-lg font-semibold text-slate-100 mb-4">Function Scores</h3>
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
          {functionScores.map((fs) => (
            <button
              key={fs.function}
              onClick={() => setSelectedFunction(selectedFunction === fs.function ? 'ALL' : fs.function)}
              className={cn(
                "p-4 rounded-xl border text-left transition-all",
                functionColors[fs.function],
                selectedFunction === fs.function ? "ring-2 ring-white/20" : "hover:bg-white/5"
              )}
            >
              <p className="text-[10px] font-black uppercase tracking-wider opacity-80">{fs.function}</p>
              <p className="text-2xl font-bold mt-1">{fs.score}%</p>
              <p className="text-[10px] opacity-60 mt-1">{fs.total} controls</p>
            </button>
          ))}
        </div>
      </div>

      {/* Categories & Controls */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden">
        <div className="p-6 border-b border-slate-800 flex items-center justify-between">
          <h3 className="text-lg font-semibold text-slate-100">
            Categories & Controls {selectedFunction !== 'ALL' && <span className="text-slate-500 text-sm">• {selectedFunction}</span>}
          </h3>
          <button
            onClick={() => setSelectedFunction('ALL')}
            className="text-xs font-bold text-slate-400 hover:text-white transition-colors"
          >
            Show All
          </button>
        </div>
        <div className="divide-y divide-slate-800">
          {filteredCategories.map((cat) => (
            <div key={cat.id}>
              <button
                onClick={() => toggleExpand(cat.id)}
                className="w-full px-6 py-4 flex items-center justify-between hover:bg-slate-800/50 transition-colors"
              >
                <div className="flex items-center gap-4">
                  <span className={cn("px-2 py-1 rounded-md text-[10px] font-black uppercase tracking-wider", functionColors[cat.function])}>
                    {cat.function}
                  </span>
                  <div className="text-left">
                    <p className="text-sm font-bold text-white">{cat.code} — {cat.name}</p>
                    <p className="text-xs text-slate-500">{cat.description}</p>
                  </div>
                </div>
                <div className="flex items-center gap-3">
                  <span className="text-xs text-slate-400">{cat.controls?.length || 0} controls</span>
                  {expanded[cat.id] ? <ChevronUp className="w-4 h-4 text-slate-500" /> : <ChevronDown className="w-4 h-4 text-slate-500" />}
                </div>
              </button>
              {expanded[cat.id] && (
                <div className="px-6 pb-4">
                  <div className="bg-slate-950/50 rounded-xl border border-slate-800 overflow-hidden">
                    <table className="w-full text-left text-sm">
                      <thead className="bg-slate-900/80 text-xs font-bold text-slate-500 uppercase tracking-wider">
                        <tr>
                          <th className="px-4 py-3">Code</th>
                          <th className="px-4 py-3">Name</th>
                          <th className="px-4 py-3">Status</th>
                          <th className="px-4 py-3">Maturity</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-800">
                        {cat.controls?.map((ctrl) => (
                          <tr key={ctrl.id} className="hover:bg-slate-900/50">
                            <td className="px-4 py-3 font-mono text-slate-400">{ctrl.code}</td>
                            <td className="px-4 py-3 text-slate-200">{ctrl.name}</td>
                            <td className="px-4 py-3">
                              <span className={cn(
                                "text-[10px] font-bold px-2 py-1 rounded uppercase",
                                ctrl.implementation === 'Implemented' ? 'bg-green-500/10 text-green-400' :
                                ctrl.implementation === 'Partially Implemented' ? 'bg-yellow-500/10 text-yellow-400' :
                                'bg-red-500/10 text-red-400'
                              )}>
                                {ctrl.implementation}
                              </span>
                            </td>
                            <td className="px-4 py-3">
                              <div className="flex items-center gap-2">
                                <div className="w-20 h-1.5 bg-slate-800 rounded-full overflow-hidden">
                                  <div
                                    className={cn("h-full rounded-full", ctrl.maturity_score >= 4 ? 'bg-green-500' : ctrl.maturity_score >= 2 ? 'bg-yellow-500' : 'bg-red-500')}
                                    style={{ width: `${(ctrl.maturity_score / 5) * 100}%` }}
                                  />
                                </div>
                                <span className="text-xs text-slate-500">{ctrl.maturity_score}/5</span>
                              </div>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      </div>
    </Layout>
  );
}
