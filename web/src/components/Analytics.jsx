import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, LineChart, Line } from 'recharts';

const API_BASE = 'http://localhost:8080/api';

function Analytics() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchStats();
  }, []);

  const fetchStats = async () => {
    try {
      const response = await axios.get(`${API_BASE}/stats`);
      setStats(response.data);
    } catch (error) {
      console.error('Failed to fetch stats:', error);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <div>Loading analytics...</div>;
  }

  if (!stats) {
    return <div>No analytics data available</div>;
  }

  const commitFrequencyData = Object.entries(stats.commitFrequency || {}).map(([month, count]) => ({
    month,
    count
  }));

  const churnData = [
    { name: 'Lines Added', value: stats.totalLinesAdded || 0 },
    { name: 'Lines Deleted', value: stats.totalLinesDeleted || 0 }
  ];

  return (
    <div>
      <h2 className="text-xl font-semibold mb-4">Repository Analytics</h2>
      
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div className="bg-gray-800 p-4 rounded-lg">
          <h3 className="text-lg font-semibold mb-2">Total Commits</h3>
          <p className="text-3xl font-bold text-blue-400">{stats.totalCommits || 0}</p>
        </div>
        <div className="bg-gray-800 p-4 rounded-lg">
          <h3 className="text-lg font-semibold mb-2">Total Files</h3>
          <p className="text-3xl font-bold text-green-400">{stats.totalFiles || 0}</p>
        </div>
        <div className="bg-gray-800 p-4 rounded-lg">
          <h3 className="text-lg font-semibold mb-2">Code Churn</h3>
          <p className="text-xl">
            <span className="text-green-400">+{stats.totalLinesAdded || 0}</span>
            {' / '}
            <span className="text-red-400">-{stats.totalLinesDeleted || 0}</span>
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
        <div className="bg-gray-800 p-4 rounded-lg">
          <h3 className="text-lg font-semibold mb-4">Commit Frequency</h3>
          <BarChart width={400} height={300} data={commitFrequencyData}>
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="month" stroke="#9CA3AF" />
            <YAxis stroke="#9CA3AF" />
            <Tooltip />
            <Legendwrapper />
            <Bar dataKey="count" fill="#3B82F6" />
          </BarChart>
        </div>

        <div className="bg-gray-800 p-4 rounded-lg">
          <h3 className="text-lg font-semibold mb-4">Code Churn Over Time</h3>
          <LineChart width={400} height={300} data={churnData}>
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="name" stroke="#9CA3AF" />
            <YAxis stroke="#9CA3AF" />
            <Tooltip />
            <Legend />
            <Line type="monotone" dataKey="value" stroke="#3B82F6" />
          </LineChart>
        </div>
      </div>

      <div className="bg-gray-800 p-4 rounded-lg">
        <h3 className="text-lg font-semibold mb-4">Most Modified Files</h3>
        <table className="w-full">
          <thead className="bg-gray-700">
            <tr>
              <th className="px-4 py-2 text-left">File</th>
              <th className="px-4 py-2 text-left">Changes</th>
              <th className="px-4 py-2 text-left">Hotspot Score</th>
            </tr>
          </thead>
          <tbody>
            {(stats.fileStats || []).slice(0, 10).map((file, index) => (
              <tr key={index} className="border-t border-gray-700">
                <td className="px-4 py-2 font-mono text-sm">{file.path}</td>
                <td className="px-4 py-2">{file.changeCount}</td>
                <td className="px-4 py-2">
                  <span className={`px-2 py-1 rounded text-sm ${
                    file.hotspotScore > 50 ? 'bg-red-600' :
                    file.hotspotScore > 20 ? 'bg-yellow-600' : 'bg-green-600'
                  }`}>
                    {file.hotspotScore}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default Analytics;
