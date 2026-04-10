import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Monitor, CheckCircle, XCircle, Clock, FileText, Bell, Shield, Lock, HardDrive } from 'lucide-react';

export function ClientDevices() {
  const [devices, setDevices] = useState([]);
  const [selectedDevice, setSelectedDevice] = useState(null);
  const [logs, setLogs] = useState([]);
  const [nudgeEvents, setNudgeEvents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState('logs');

  useEffect(() => {
    api.get('/client/devices')
      .then(data => {
        const deviceList = data || [];
        setDevices(deviceList);
        setLoading(false);
        if (deviceList.length > 0) {
          selectDevice(deviceList[0]);
        }
      })
      .catch(err => {
        console.error('Failed to fetch devices:', err);
        setDevices([]);
        setLoading(false);
      });
  }, []);

  const selectDevice = (device) => {
    setSelectedDevice(device);
    setTab('logs');
    Promise.all([
      api.get(`/client/logs?device_id=${device.device_id}`),
      api.get(`/client/nudge-events?device_id=${device.device_id}`)
    ]).then(([l, n]) => {
      setLogs(l || []);
      setNudgeEvents(n || []);
    }).catch(err => {
      console.error('Failed to fetch device details:', err);
      setLogs([]);
      setNudgeEvents([]);
    });
  };

  const statusIcon = (status) => {
    switch (status) {
      case 'active': return <CheckCircle className="w-4 h-4 text-green-400" />;
      case 'quarantined': return <Shield className="w-4 h-4 text-red-400" />;
      default: return <Clock className="w-4 h-4 text-slate-500" />;
    }
  };

  if (loading) return <Layout title="Client Devices"><div className="p-8">Loading devices...</div></Layout>;

  return (
    <Layout title="Client Devices">
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 h-[calc(100vh-140px)]">
        {/* Device List */}
        <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden flex flex-col">
          <div className="p-4 border-b border-slate-800">
            <h3 className="text-sm font-bold text-slate-200 uppercase tracking-wider">Registered Devices</h3>
            <p className="text-xs text-slate-500 mt-1">{devices.length} device{devices.length !== 1 ? 's' : ''} reporting</p>
          </div>
          <div className="flex-1 overflow-y-auto">
            {devices?.map((d) => (
              <button
                key={d.device_id}
                onClick={() => selectDevice(d)}
                className={cn(
                  "w-full px-4 py-3 flex items-center gap-3 text-left border-b border-slate-800 hover:bg-slate-800/50 transition-colors",
                  selectedDevice?.device_id === d.device_id ? "bg-slate-800/70" : ""
                )}
              >
                <div className="w-10 h-10 rounded-xl bg-slate-950 border border-slate-800 flex items-center justify-center">
                  <Monitor className="w-5 h-5 text-blue-400" />
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-bold text-slate-200 truncate">{d.hostname}</p>
                  <p className="text-xs text-slate-500 truncate">{d.os} • {d.os_version}</p>
                </div>
                {statusIcon(d.status)}
              </button>
            ))}
            {(!devices || devices.length === 0) && (
              <div className="p-8 text-center text-slate-500 text-sm">No client devices registered yet.</div>
            )}
          </div>
        </div>

        {/* Device Details */}
        <div className="lg:col-span-2 bg-slate-900 rounded-xl border border-slate-800 overflow-hidden flex flex-col">
          {selectedDevice ? (
            <>
              <div className="p-6 border-b border-slate-800">
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-4">
                    <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-600 to-indigo-700 flex items-center justify-center shadow-lg">
                      <Monitor className="w-7 h-7 text-white" />
                    </div>
                    <div>
                      <h3 className="text-xl font-bold text-white">{selectedDevice.hostname}</h3>
                      <p className="text-xs text-slate-500">{selectedDevice.device_id}</p>
                    </div>
                  </div>
                  <span className={cn("text-xs font-bold px-3 py-1 rounded-full uppercase",
                    selectedDevice.status === 'active' ? 'bg-green-500/10 text-green-400' :
                    selectedDevice.status === 'quarantined' ? 'bg-red-500/10 text-red-400' :
                    'bg-slate-700 text-slate-400'
                  )}>
                    {selectedDevice.status}
                  </span>
                </div>

                <div className="grid grid-cols-2 md:grid-cols-4 gap-3 mt-6">
                  <SecurityBadge icon={Lock} label="Screen Lock" active={selectedDevice.screen_lock_enabled} />
                  <SecurityBadge icon={Shield} label="MFA" active={selectedDevice.mfa_enabled} />
                  <SecurityBadge icon={HardDrive} label="Disk Encrypted" active={selectedDevice.disk_encrypted} />
                  <SecurityBadge icon={CheckCircle} label="Firewall" active={selectedDevice.firewall_active} />
                </div>

                <div className="grid grid-cols-2 gap-4 mt-4 text-sm">
                  <div className="bg-slate-950/50 rounded-lg p-3 border border-slate-800">
                    <p className="text-xs text-slate-500 uppercase font-bold">Last Seen</p>
                    <p className="text-slate-200">{new Date(selectedDevice.last_seen_at).toLocaleString()}</p>
                  </div>
                  <div className="bg-slate-950/50 rounded-lg p-3 border border-slate-800">
                    <p className="text-xs text-slate-500 uppercase font-bold">IP Address</p>
                    <p className="text-slate-200">{selectedDevice.ip_address || '—'}</p>
                  </div>
                </div>
              </div>

              {/* Tabs */}
              <div className="flex border-b border-slate-800">
                <button
                  onClick={() => setTab('logs')}
                  className={cn("px-6 py-3 text-sm font-bold flex items-center gap-2 transition-colors",
                    tab === 'logs' ? "text-blue-400 border-b-2 border-blue-400 bg-slate-800/30" : "text-slate-500 hover:text-slate-300"
                  )}
                >
                  <FileText className="w-4 h-4" />
                  Logs ({logs.length})
                </button>
                <button
                  onClick={() => setTab('nudges')}
                  className={cn("px-6 py-3 text-sm font-bold flex items-center gap-2 transition-colors",
                    tab === 'nudges' ? "text-blue-400 border-b-2 border-blue-400 bg-slate-800/30" : "text-slate-500 hover:text-slate-300"
                  )}
                >
                  <Bell className="w-4 h-4" />
                  Nudge Events ({nudgeEvents.length})
                </button>
              </div>

              {/* Tab Content */}
              <div className="flex-1 overflow-y-auto p-4">
                {tab === 'logs' && (
                  <div className="space-y-2">
                    {logs?.map((log) => (
                      <div key={log.id} className="p-3 bg-slate-950/50 rounded-lg border border-slate-800">
                        <div className="flex items-center justify-between mb-1">
                          <span className={cn("text-[10px] font-bold px-2 py-0.5 rounded uppercase",
                            log.level === 'error' || log.level === 'critical' ? 'bg-red-500/10 text-red-400' :
                            log.level === 'warning' ? 'bg-yellow-500/10 text-yellow-400' :
                            'bg-green-500/10 text-green-400'
                          )}>
                            {log.level}
                          </span>
                          <span className="text-[10px] text-slate-500">{new Date(log.timestamp).toLocaleString()}</span>
                        </div>
                        <p className="text-sm text-slate-300">{log.message}</p>
                        <p className="text-xs text-slate-500 mt-1">Source: {log.source} • Category: {log.category}</p>
                      </div>
                    ))}
                    {(!logs || logs.length === 0) && <p className="text-sm text-slate-500 text-center py-8">No logs for this device.</p>}
                  </div>
                )}
                {tab === 'nudges' && (
                  <div className="space-y-2">
                    {nudgeEvents?.map((ev) => (
                      <div key={ev.id} className="p-3 bg-slate-950/50 rounded-lg border border-slate-800 flex items-start justify-between">
                        <div>
                          <p className="text-sm font-bold text-slate-200">{ev.nudge_type}</p>
                          <p className="text-xs text-slate-400">Action: {ev.action}</p>
                          {ev.context && <p className="text-xs text-slate-500 mt-1">{ev.context}</p>}
                        </div>
                        <span className="text-[10px] text-slate-500">{new Date(ev.timestamp).toLocaleString()}</span>
                      </div>
                    ))}
                    {(!nudgeEvents || nudgeEvents.length === 0) && <p className="text-sm text-slate-500 text-center py-8">No nudge events for this device.</p>}
                  </div>
                )}
              </div>
            </>
          ) : (
            <div className="flex-1 flex items-center justify-center text-slate-500">
              Select a device to view details
            </div>
          )}
        </div>
      </div>
    </Layout>
  );
}

function SecurityBadge({ icon: Icon, label, active }) {
  return (
    <div className={cn("flex items-center gap-2 px-3 py-2 rounded-lg border",
      active ? "bg-green-500/10 border-green-500/20 text-green-400" : "bg-red-500/10 border-red-500/20 text-red-400"
    )}>
      <Icon className="w-4 h-4" />
      <span className="text-xs font-bold">{label}</span>
      {active ? <CheckCircle className="w-3 h-3 ml-auto" /> : <XCircle className="w-3 h-3 ml-auto" />}
    </div>
  );
}
