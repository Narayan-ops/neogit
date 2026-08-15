import React, { useState, useEffect } from 'react';
import CommitGraph from './components/CommitGraph';
import BranchView from './components/BranchView';
import Analytics from './components/Analytics';
import axios from 'axios';

const API_BASE = 'http://localhost:8080/api';

function App() {
  const [activeTab, setActiveTab] = useState('graph');
  const [commits, setCommits] = useState([]);
  const [branches, setBranches] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    try {
      setLoading(true);
      const [commitsRes, branchesRes] = await Promise.all([
        axios.get(`${API_BASE}/commits`),
        axios.get(`${API_BASE}/branches`)
      ]);
      setCommits(commitsRes.data);
      setBranches(branchesRes.data);
    } catch (error) {
      console.error('Failed to fetch data:', error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <header className="bg-gray-800 border-b border-gray-700 p-4">
        <h1 className="text-2xl font-bold">NeoGit Dashboard</h1>
      </header>

      <nav className="bg-gray-800 border-b border-gray-700">
        <div className="flex space-x-4 p-4">
          <button
            onClick={() => setActiveTab('graph')}
            className={`px-4 py-2 rounded ${
              activeTab === 'graph' ? 'bg-blue-600' : 'bg-gray-700 hover:bg-gray-600'
            }`}
          >
            Commit Graph
          </button>
          <button
            onClick={() => setActiveTab('branches')}
            className={`px-4 py-2 rounded ${
              activeTab === 'branches' ? 'bg-blue-600' : 'bg-gray-700 hover:bg-gray-600'
            }`}
          >
            Branches
          </button>
          <button
            onClick={() => setActiveTab('analytics')}
            className={`px-4 py-2 rounded ${
              activeTab === 'analytics' ? 'bg-blue-600' : 'bg-gray-700 hover:bg-gray-600'
            }`}
          >
            Analytics
          </button>
        </div>
      </nav>

      <main className="p-6">
        {loading ? (
          <div className="text-center py-8">Loading...</div>
        ) : (
          <>
            {activeTab === 'graph' && <CommitGraph commits={commits} />}
            {activeTab === 'branches' && <BranchView branches={branches} />}
            {activeTab === 'analytics' && <Analytics />}
          </>
        )}
      </main>
    </div>
  );
}

export default App;
