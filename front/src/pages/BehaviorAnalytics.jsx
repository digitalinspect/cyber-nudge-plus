import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { BarChart3, UserCheck, AlertCircle, TrendingUp, TrendingDown, Minus } from 'lucide-react';

export function BehaviorAnalytics() {
  const [behaviors, setBehaviors] = useState([]);
  const [myBehavior, setMyBehavior] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      api.get('/behaviors'),
      api.get('/behaviors/my')
    ])
      .then(([b, mb]) => {
        setBehaviors(b);
        setMyBehavior(mb);
        setLoading(false);
      })
      .catch(err => {
        console.error("Failed to fetch behavior data", err);
        setLoading(false);
      });
  }, []);

  const getScoreColor = (score) => {
    if (score >= 80) return 'text-green-400';
    if (score >= 60) return 'text-yellow-400';
    if (score >= 40) return 'text-orange-400';
    return 'text-red-400';
  };

  if (loading) return <Layout title="Behavior Analytics"><div className="p-8">Loading behavior analytics...</div></Layout>;

  return (
    <Layout title="Behavior Analytics">
      {/* My Score Card */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 p-6 mb-6">
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-lg font-semibold text-slate-100 flex items-center gap-2">
            <BarChart3 className="w-5 h-5 text-blue-400" />
            My Security Behavior
          </h3>
        </div>
        {myBehavior && (
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-5 text-center">
              <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2">Security Score</p>
              <p className={cn("text-5xl font-black", getScoreColor(myBehavior.security_score || 50))}>
                {myBehavior.security_score || 50}
              </p>
            </div>
            <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-5 text-center">
              <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2">Training Completed</p>
              <p className="text-3xl font-bold text-white">{myBehavior.training_completed || 0}</p>
            </div>
            <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-5 text-center">
              <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2">Positive Actions</p>
              <div className="flex items-center justify-center gap-2">
                <TrendingUp className="w-5 h-5 text-green-400" />
                <p className="text-3xl font-bold text-white">{myBehavior.positive_actions_count || 0}</p>
              </div>
            </div>
            <div className="bg-slate-950/50 rounded-xl border border-slate-800 p-5 text-center">
              <p className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2">Risky Actions</p>
              <div className="flex items-center justify-center gap-2">
                <TrendingDown className="w-5 h-5 text-red-400" />
                <p className="text-3xl font-bold text-white">{myBehavior.risky_actions_count || 0}</p>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Organization Leaderboard */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 p-6">
        <h3 className="text-lg font-semibold text-slate-100 mb-4">Organization Leaderboard</h3>
        <div className="overflow-hidden rounded-xl border border-slate-800">
          <table className="w-full text-left text-sm">
            <thead className="bg-slate-950/50 text-xs font-bold text-slate-500 uppercase tracking-wider">
              <tr>
                <th className="px-4 py-3">User</th>
                <th className="px-4 py-3">Department</th>
                <th className="px-4 py-3">Security Score</th>
                <th className="px-4 py-3">Training</th>
                <th className="px-4 py-3">Phishing Pass Rate</th>
                <th className="px-4 py-3">Trend</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {behaviors.length === 0 && (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-slate-500 text-sm">No behavior data available yet.</td>
                </tr>
              )}
              {behaviors
                .sort((a, b) => (b.security_score || 0) - (a.security_score || 0))
                .map((b, idx) => {
                  const passRate = b.phishing_tests_taken > 0
                    ? Math.round((b.phishing_tests_passed / b.phishing_tests_taken) * 100)
                    : 0;
                  const trend = (b.positive_actions_count || 0) > (b.risky_actions_count || 0) ? 'up' : (b.positive_actions_count || 0) < (b.risky_actions_count || 0) ? 'down' : 'flat';
                  return (
                    <tr key={b.id} className="hover:bg-slate-800/50">
                      <td className="px-4 py-3">
                        <div className="flex items-center gap-3">
                          <div className="w-8 h-8 rounded-full bg-gradient-to-br from-slate-700 to-slate-800 flex items-center justify-center text-xs font-bold text-white">
                            {b.user?.username?.charAt(0).toUpperCase() || '?'}
                          </div>
                          <span className="text-slate-200 font-medium">{b.user?.username || 'Unknown'}</span>
                        </div>
                      </td>
                      <td className="px-4 py-3 text-slate-400">{b.department || '—'}</td>
                      <td className="px-4 py-3">
                        <div className="flex items-center gap-3">
                          <div className="w-24 h-2 bg-slate-800 rounded-full overflow-hidden">
                            <div
                              className={cn("h-full rounded-full", (b.security_score || 0) >= 80 ? 'bg-green-500' : (b.security_score || 0) >= 60 ? 'bg-yellow-500' : (b.security_score || 0) >= 40 ? 'bg-orange-500' : 'bg-red-500')}
                              style={{ width: `${b.security_score || 0}%` }}
                            />
                          </div>
                          <span className={cn("text-sm font-bold", getScoreColor(b.security_score || 0))}>{b.security_score || 0}</span>
                        </div>
                      </td>
                      <td className="px-4 py-3 text-slate-400">{b.training_completed || 0}</td>
                      <td className="px-4 py-3">
                        <span className={cn("text-xs font-bold", passRate >= 80 ? 'text-green-400' : passRate >= 50 ? 'text-yellow-400' : 'text-red-400')}>
                          {passRate}%
                        </span>
                      </td>
                      <td className="px-4 py-3">
                        {trend === 'up' ? <TrendingUp className="w-4 h-4 text-green-400" /> :
                         trend === 'down' ? <TrendingDown className="w-4 h-4 text-red-400" /> :
                         <Minus className="w-4 h-4 text-slate-500" />}
                      </td>
                    </tr>
                  );
                })}
            </tbody>
          </table>
        </div>
      </div>
    </Layout>
  );
}
