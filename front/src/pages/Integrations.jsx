import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Plug, Send, Mail, MessageSquare, CheckCircle, XCircle, RefreshCw, AlertTriangle } from 'lucide-react';

export function Integrations() {
  const [status, setStatus] = useState(null);
  const [loading, setLoading] = useState(true);
  const [slackMsg, setSlackMsg] = useState('');
  const [teamsTitle, setTeamsTitle] = useState('');
  const [teamsText, setTeamsText] = useState('');
  const [emailTo, setEmailTo] = useState('');
  const [emailSubject, setEmailSubject] = useState('');
  const [emailBody, setEmailBody] = useState('');
  const [actionLoading, setActionLoading] = useState({});

  useEffect(() => {
    api.get('/integrations/status')
      .then(data => {
        setStatus(data);
        setLoading(false);
      })
      .catch(err => {
        console.error(err);
        setLoading(false);
      });
  }, []);

  const sendSlack = async () => {
    setActionLoading(prev => ({ ...prev, slack: true }));
    try {
      await api.post('/integrations/slack', { message: slackMsg || 'Hello from Cyber Risk Platform!' });
      alert('Slack message sent (or logged in mock mode)');
      setSlackMsg('');
    } catch (err) {
      alert(err.message);
    } finally {
      setActionLoading(prev => ({ ...prev, slack: false }));
    }
  };

  const sendTeams = async () => {
    setActionLoading(prev => ({ ...prev, teams: true }));
    try {
      await api.post('/integrations/teams', { title: teamsTitle || 'Alert', text: teamsText || 'Notification from Cyber Risk Platform' });
      alert('Teams message sent (or logged in mock mode)');
      setTeamsTitle('');
      setTeamsText('');
    } catch (err) {
      alert(err.message);
    } finally {
      setActionLoading(prev => ({ ...prev, teams: false }));
    }
  };

  const sendEmail = async () => {
    setActionLoading(prev => ({ ...prev, email: true }));
    try {
      await api.post('/integrations/email', {
        to: emailTo ? [emailTo] : ['admin@example.com'],
        subject: emailSubject || 'Test Email',
        body: emailBody || '<p>Hello from Cyber Risk Platform</p>'
      });
      alert('Email sent (or logged in mock mode)');
      setEmailTo('');
      setEmailSubject('');
      setEmailBody('');
    } catch (err) {
      alert(err.message);
    } finally {
      setActionLoading(prev => ({ ...prev, email: false }));
    }
  };

  if (loading) return <Layout title="Integrations"><div className="p-8">Loading integrations...</div></Layout>;

  return (
    <Layout title="Integrations">
      {/* Status Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-5 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className={cn("p-2 rounded-lg", status?.slack ? 'bg-green-500/20 text-green-400' : 'bg-slate-800 text-slate-500')}>
              <MessageSquare className="w-5 h-5" />
            </div>
            <div>
              <p className="text-sm font-bold text-slate-200">Slack</p>
              <p className="text-xs text-slate-500">Webhook notifications</p>
            </div>
          </div>
          {status?.slack ? <CheckCircle className="w-5 h-5 text-green-400" /> : <XCircle className="w-5 h-5 text-slate-600" />}
        </div>
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-5 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className={cn("p-2 rounded-lg", status?.teams ? 'bg-blue-500/20 text-blue-400' : 'bg-slate-800 text-slate-500')}>
              <MessageSquare className="w-5 h-5" />
            </div>
            <div>
              <p className="text-sm font-bold text-slate-200">Microsoft Teams</p>
              <p className="text-xs text-slate-500">Webhook notifications</p>
            </div>
          </div>
          {status?.teams ? <CheckCircle className="w-5 h-5 text-green-400" /> : <XCircle className="w-5 h-5 text-slate-600" />}
        </div>
      </div>

      {!status?.slack && !status?.teams && (
        <div className="bg-yellow-500/10 border border-yellow-500/20 rounded-xl p-4 mb-6 flex items-start gap-3">
          <AlertTriangle className="w-5 h-5 text-yellow-400 flex-shrink-0 mt-0.5" />
          <div>
            <p className="text-sm font-bold text-yellow-400">Integration Environment Variables Not Set</p>
            <p className="text-xs text-slate-400 mt-1">
              Messages will be logged to the server console in mock mode. Set SLACK_WEBHOOK_URL and/or TEAMS_WEBHOOK_URL to enable real delivery.
            </p>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Slack */}
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-6">
          <div className="flex items-center gap-2 mb-4">
            <MessageSquare className="w-5 h-5 text-green-400" />
            <h3 className="text-lg font-semibold text-slate-100">Slack</h3>
          </div>
          <textarea
            value={slackMsg}
            onChange={e => setSlackMsg(e.target.value)}
            placeholder="Enter message..."
            className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-green-500 outline-none mb-3"
            rows={3}
          />
          <button
            onClick={sendSlack}
            disabled={actionLoading.slack}
            className="w-full flex items-center justify-center gap-2 px-4 py-2 bg-green-600 hover:bg-green-700 disabled:opacity-50 text-white rounded-xl text-sm font-bold transition-all"
          >
            {actionLoading.slack ? <RefreshCw className="w-4 h-4 animate-spin" /> : <Send className="w-4 h-4" />}
            Send to Slack
          </button>
        </div>

        {/* Teams */}
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-6">
          <div className="flex items-center gap-2 mb-4">
            <MessageSquare className="w-5 h-5 text-blue-400" />
            <h3 className="text-lg font-semibold text-slate-100">Microsoft Teams</h3>
          </div>
          <input
            value={teamsTitle}
            onChange={e => setTeamsTitle(e.target.value)}
            placeholder="Title"
            className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none mb-3"
          />
          <textarea
            value={teamsText}
            onChange={e => setTeamsText(e.target.value)}
            placeholder="Message text..."
            className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-blue-500 outline-none mb-3"
            rows={2}
          />
          <button
            onClick={sendTeams}
            disabled={actionLoading.teams}
            className="w-full flex items-center justify-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-xl text-sm font-bold transition-all"
          >
            {actionLoading.teams ? <RefreshCw className="w-4 h-4 animate-spin" /> : <Send className="w-4 h-4" />}
            Send to Teams
          </button>
        </div>

        {/* Email */}
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-6">
          <div className="flex items-center gap-2 mb-4">
            <Mail className="w-5 h-5 text-purple-400" />
            <h3 className="text-lg font-semibold text-slate-100">Email</h3>
          </div>
          <input
            value={emailTo}
            onChange={e => setEmailTo(e.target.value)}
            placeholder="To: admin@example.com"
            className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-purple-500 outline-none mb-3"
          />
          <input
            value={emailSubject}
            onChange={e => setEmailSubject(e.target.value)}
            placeholder="Subject"
            className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-purple-500 outline-none mb-3"
          />
          <textarea
            value={emailBody}
            onChange={e => setEmailBody(e.target.value)}
            placeholder="HTML body..."
            className="w-full bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-white focus:border-purple-500 outline-none mb-3"
            rows={2}
          />
          <button
            onClick={sendEmail}
            disabled={actionLoading.email}
            className="w-full flex items-center justify-center gap-2 px-4 py-2 bg-purple-600 hover:bg-purple-700 disabled:opacity-50 text-white rounded-xl text-sm font-bold transition-all"
          >
            {actionLoading.email ? <RefreshCw className="w-4 h-4 animate-spin" /> : <Send className="w-4 h-4" />}
            Send Email
          </button>
        </div>
      </div>
    </Layout>
  );
}
