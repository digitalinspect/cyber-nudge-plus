import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { Dashboard } from './pages/Dashboard';
import { Vulnerabilities } from './pages/Vulnerabilities';
import { Compliance } from './pages/Compliance';
import { AssetInventory } from './pages/AssetInventory';
import { News } from './pages/News';
import { CVEList } from './pages/CVEList';
import { Login } from './pages/Login';
import { UserManagement } from './pages/UserManagement';
import { AssetDetails } from './pages/AssetDetails';
import { NISTDashboard } from './pages/NISTDashboard';
import { RiskAssessments } from './pages/RiskAssessments';
import { Incidents } from './pages/Incidents';
import { Nudges } from './pages/Nudges';
import { BehaviorAnalytics } from './pages/BehaviorAnalytics';
import { Reports } from './pages/Reports';
import { Integrations } from './pages/Integrations';
import { ClientDevices } from './pages/ClientDevices';
import { AgentDownload } from './pages/AgentDownload';
import { Navigate } from 'react-router-dom';

const ProtectedRoute = ({ children }) => {
  const user = localStorage.getItem('user');
  if (!user) {
    return <Navigate to="/login" replace />;
  }
  return children;
};

function App() {
  return (
    <Router>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/" element={<ProtectedRoute><Dashboard /></ProtectedRoute>} />
        <Route path="/nist" element={<ProtectedRoute><NISTDashboard /></ProtectedRoute>} />
        <Route path="/risk-assessments" element={<ProtectedRoute><RiskAssessments /></ProtectedRoute>} />
        <Route path="/incidents" element={<ProtectedRoute><Incidents /></ProtectedRoute>} />
        <Route path="/vulnerabilities" element={<ProtectedRoute><Vulnerabilities /></ProtectedRoute>} />
        <Route path="/compliance" element={<ProtectedRoute><Compliance /></ProtectedRoute>} />
        <Route path="/inventory" element={<ProtectedRoute><AssetInventory /></ProtectedRoute>} />
        <Route path="/inventory/:id" element={<ProtectedRoute><AssetDetails /></ProtectedRoute>} />
        <Route path="/nudges" element={<ProtectedRoute><Nudges /></ProtectedRoute>} />
        <Route path="/behavior" element={<ProtectedRoute><BehaviorAnalytics /></ProtectedRoute>} />
        <Route path="/reports" element={<ProtectedRoute><Reports /></ProtectedRoute>} />
        <Route path="/integrations" element={<ProtectedRoute><Integrations /></ProtectedRoute>} />
        <Route path="/client-devices" element={<ProtectedRoute><ClientDevices /></ProtectedRoute>} />
        <Route path="/download-agent" element={<ProtectedRoute><AgentDownload /></ProtectedRoute>} />
        <Route path="/news" element={<ProtectedRoute><News /></ProtectedRoute>} />
        <Route path="/cves" element={<ProtectedRoute><CVEList /></ProtectedRoute>} />
        <Route path="/users" element={<ProtectedRoute><UserManagement /></ProtectedRoute>} />
      </Routes>
    </Router>
  );
}

export default App;
