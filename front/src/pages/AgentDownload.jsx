import React, { useState, useEffect } from 'react';
import { Layout } from '../components/Layout';
import { api } from '../lib/api';
import { cn } from '../lib/utils';
import { Download, Copy, CheckCircle, Monitor, Apple, Terminal, RefreshCw, ExternalLink, Shield, QrCode } from 'lucide-react';

export function AgentDownload() {
  const [token, setToken] = useState('');
  const [loading, setLoading] = useState(false);
  const [copied, setCopied] = useState(false);
  const [activeTab, setActiveTab] = useState('windows');
  const [showQR, setShowQR] = useState(false);

  // Generate enrollment token on load
  useEffect(() => {
    generateToken();
  }, []);

  const generateToken = async () => {
    setLoading(true);
    try {
      // Use existing user token for enrollment
      const userToken = localStorage.getItem('token');
      if (userToken) {
        setToken(userToken);
      }
    } catch (err) {
      console.error('Failed to get token:', err);
    }
    setLoading(false);
  };

  const copyToken = () => {
    navigator.clipboard.writeText(token);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const getServerUrl = () => {
    return window.location.origin + '/api';
  };

  const getInstallCommand = (platform) => {
    const serverUrl = getServerUrl();
    switch (platform) {
      case 'windows':
        return `powershell -Command "& {Invoke-WebRequest -Uri '${serverUrl}/client/download/windows' -OutFile 'cyber-agent.exe'; Start-Process .\\cyber-agent.exe -ArgumentList '-token ${token} -server ${serverUrl}' -Wait}"`;
      case 'macos':
        return `curl -fsSL "${serverUrl}/client/download/macos" -o cyber-agent && chmod +x cyber-agent && ./cyber-agent -token "${token}" -server "${serverUrl}"`;
      case 'linux':
        return `curl -fsSL "${serverUrl}/client/download/linux" -o cyber-agent && chmod +x cyber-agent && ./cyber-agent -token "${token}" -server "${serverUrl}"`;
      default:
        return '';
    }
  };

  const platforms = [
    { id: 'windows', name: 'Windows', icon: Monitor, color: 'bg-blue-500' },
    { id: 'macos', name: 'macOS', icon: Apple, color: 'bg-slate-700' },
    { id: 'linux', name: 'Linux', icon: Terminal, color: 'bg-orange-500' },
  ];

  return (
    <Layout title="Download Agent">
      <div className="max-w-4xl mx-auto space-y-6">
        {/* Header */}
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-20 h-20 bg-blue-600 rounded-3xl mb-4 shadow-xl shadow-blue-600/20">
            <Shield className="w-10 h-10 text-white" />
          </div>
          <h2 className="text-2xl font-bold text-white mb-2">Install Cyber Agent</h2>
          <p className="text-slate-400">Protect your device with continuous security monitoring</p>
        </div>

        {/* Enrollment Token Card */}
        <div className="bg-slate-900 rounded-2xl border border-slate-800 p-6">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-lg font-bold text-white flex items-center gap-2">
              <CheckCircle className="w-5 h-5 text-green-400" />
              Your Enrollment Token
            </h3>
            <button
              onClick={generateToken}
              disabled={loading}
              className="text-slate-400 hover:text-white transition-colors"
              title="Refresh Token"
            >
              <RefreshCw className={cn("w-4 h-4", loading && "animate-spin")} />
            </button>
          </div>
          
          <div className="bg-slate-950 rounded-xl border border-slate-800 p-4 mb-4">
            <div className="flex items-center gap-3">
              <code className="flex-1 text-sm text-green-400 font-mono truncate">
                {token || 'Loading...'}
              </code>
              <button
                onClick={copyToken}
                className={cn(
                  "flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-bold transition-all",
                  copied 
                    ? "bg-green-500/20 text-green-400" 
                    : "bg-blue-600 hover:bg-blue-700 text-white"
                )}
              >
                {copied ? <CheckCircle className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                {copied ? 'Copied!' : 'Copy'}
              </button>
            </div>
          </div>

          <div className="flex items-center gap-4">
            <button
              onClick={() => setShowQR(!showQR)}
              className="flex items-center gap-2 text-sm text-slate-400 hover:text-white transition-colors"
            >
              <QrCode className="w-4 h-4" />
              {showQR ? 'Hide QR Code' : 'Show QR Code'}
            </button>
            <span className="text-slate-600">|</span>
            <span className="text-sm text-slate-500">
              This token expires in 24 hours
            </span>
          </div>

          {showQR && (
            <div className="mt-4 p-8 bg-white rounded-xl flex items-center justify-center">
              <div className="text-center">
                <div className="w-48 h-48 bg-slate-900 rounded-lg flex items-center justify-center mb-4">
                  {/* Simple QR Code placeholder - in production use a QR library */}
                  <div className="grid grid-cols-8 gap-1 w-40 h-40">
                    {Array.from({ length: 64 }).map((_, i) => (
                      <div 
                        key={i} 
                        className={cn(
                          "w-full h-full rounded-sm",
                          Math.random() > 0.5 ? "bg-black" : "bg-white"
                        )}
                      />
                    ))}
                  </div>
                </div>
                <p className="text-sm text-slate-600">Scan with mobile app</p>
              </div>
            </div>
          )}
        </div>

        {/* Platform Selection */}
        <div className="grid grid-cols-3 gap-4">
          {platforms.map((platform) => (
            <button
              key={platform.id}
              onClick={() => setActiveTab(platform.id)}
              className={cn(
                "flex flex-col items-center gap-3 p-6 rounded-2xl border transition-all",
                activeTab === platform.id
                  ? "bg-blue-600/10 border-blue-500/50 text-white"
                  : "bg-slate-900 border-slate-800 text-slate-400 hover:border-slate-700"
              )}
            >
              <div className={cn("w-12 h-12 rounded-xl flex items-center justify-center", platform.color)}>
                <platform.icon className="w-6 h-6 text-white" />
              </div>
              <span className="font-bold">{platform.name}</span>
            </button>
          ))}
        </div>

        {/* Installation Instructions */}
        <div className="bg-slate-900 rounded-2xl border border-slate-800 p-6">
          <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
            <Terminal className="w-5 h-5 text-blue-400" />
            Quick Install - {platforms.find(p => p.id === activeTab)?.name}
          </h3>

          <div className="space-y-4">
            {/* One-liner command */}
            <div>
              <label className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2 block">
                Option 1: One-Click Install (Copy & Paste in Terminal)
              </label>
              <div className="bg-slate-950 rounded-xl border border-slate-800 p-4 relative group">
                <code className="text-sm text-green-400 font-mono break-all block pr-12">
                  {getInstallCommand(activeTab)}
                </code>
                <button
                  onClick={() => {
                    navigator.clipboard.writeText(getInstallCommand(activeTab));
                    alert('Command copied!');
                  }}
                  className="absolute right-2 top-1/2 -translate-y-1/2 p-2 text-slate-400 hover:text-white opacity-0 group-hover:opacity-100 transition-opacity"
                >
                  <Copy className="w-4 h-4" />
                </button>
              </div>
            </div>

            {/* Manual steps */}
            <div>
              <label className="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2 block">
                Option 2: Manual Setup
              </label>
              <div className="space-y-2">
                {activeTab === 'windows' && (
                  <>
                    <Step number={1} text="Download the Windows agent (.exe file)" />
                    <Step number={2} text="Open Command Prompt as Administrator" />
                    <Step number={3} text={`Run: cyber-agent.exe -token "${token?.slice(0, 20)}..." -server "${getServerUrl()}"`} />
                  </>
                )}
                {activeTab === 'macos' && (
                  <>
                    <Step number={1} text="Open Terminal" />
                    <Step number={2} text="Download: curl -O [download-link]" />
                    <Step number={3} text={`Run: ./cyber-agent -token "${token?.slice(0, 20)}..." -server "${getServerUrl()}"`} />
                  </>
                )}
                {activeTab === 'linux' && (
                  <>
                    <Step number={1} text="Open Terminal" />
                    <Step number={2} text="Download: curl -O [download-link]" />
                    <Step number={3} text={`Run: ./cyber-agent -token "${token?.slice(0, 20)}..." -server "${getServerUrl()}"`} />
                  </>
                )}
              </div>
            </div>

            {/* Download Button */}
            <div className="pt-4 border-t border-slate-800">
              <a
                href={`${getServerUrl()}/client/download/${activeTab}`}
                className="inline-flex items-center gap-2 px-6 py-3 bg-blue-600 hover:bg-blue-700 text-white rounded-xl font-bold transition-all"
              >
                <Download className="w-5 h-5" />
                Download Agent for {platforms.find(p => p.id === activeTab)?.name}
              </a>
            </div>
          </div>
        </div>

        {/* What happens after install */}
        <div className="bg-slate-900/50 rounded-2xl border border-slate-800 p-6">
          <h3 className="text-lg font-bold text-white mb-4">What happens after installation?</h3>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <Feature 
              icon={Monitor}
              title="Auto-Registration"
              description="Your device automatically appears in the Client Devices dashboard"
            />
            <Feature 
              icon={Shield}
              title="Security Monitoring"
              description="Continuous monitoring of MFA, encryption, firewall, and antivirus status"
            />
            <Feature 
              icon={CheckCircle}
              title="Earn Points"
              description="Get rewarded for keeping your device secure with gamification"
            />
          </div>
        </div>

        {/* Need help */}
        <div className="text-center">
          <p className="text-slate-400 text-sm">
            Need help?{' '}
            <a href="#" className="text-blue-400 hover:text-blue-300 inline-flex items-center gap-1">
              View installation guide <ExternalLink className="w-3 h-3" />
            </a>
          </p>
        </div>
      </div>
    </Layout>
  );
}

function Step({ number, text }) {
  return (
    <div className="flex items-start gap-3">
      <span className="flex-shrink-0 w-6 h-6 rounded-full bg-blue-600 text-white text-xs font-bold flex items-center justify-center">
        {number}
      </span>
      <code className="text-sm text-slate-300 font-mono">{text}</code>
    </div>
  );
}

function Feature({ icon: Icon, title, description }) {
  return (
    <div className="p-4 bg-slate-900 rounded-xl border border-slate-800">
      <Icon className="w-8 h-8 text-blue-400 mb-3" />
      <h4 className="font-bold text-white mb-1">{title}</h4>
      <p className="text-sm text-slate-400">{description}</p>
    </div>
  );
}
