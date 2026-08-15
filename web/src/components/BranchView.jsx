import React from 'react';

function BranchView({ branches }) {
  return (
    <div>
      <h2 className="text-xl font-semibold mb-4">Branches</h2>
      <div className="bg-gray-800 rounded-lg overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-700">
            <tr>
              <th className="px-4 py-2 text-left">Branch Name</th>
              <th className="px-4 py-2 text-left">Head Commit</th>
              <th className="px-4 py-2 text-left">Status</th>
            </tr>
          </thead>
          <tbody>
            {branches.map((branch, index) => (
              <tr key={index} className="border-t border-gray-700">
                <td className="px-4 py-2">{branch.name}</td>
                <td className="px-4 py-2 font-mono text-sm">{branch.head.substring(0, 7)}</td>
                <td className="px-4 py-2">
                  {branch.isCurrent ? (
                    <span className="px-2 py-1 bg-green-600 rounded text-sm">Current</span>
                  ) : (
                    <span className="px-2 py-1 bg-gray-600 rounded text-sm">Inactive</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default BranchView;
