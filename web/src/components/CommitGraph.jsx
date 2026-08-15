import React, { useEffect, useRef, useState } from 'react';
import * as d3 from 'd3';

function CommitGraph({ commits }) {
  const svgRef = useRef();
  const [selectedCommit, setSelectedCommit] = useState(null);

  useEffect(() => {
    if (!commits.length) return;

    const width = svgRef.current.clientWidth;
    const height = 600;

    // Clear previous content
    d3.select(svgRef.current).selectAll('*').remove();

    const svg = d3.select(svgRef.current)
      .attr('width', width)
      .attr('height', height);

    // Create a simple hierarchical layout
    const nodes = commits.map((commit, index) => ({
      id: commit.hash,
      hash: commit.hash,
      author: commit.author,
      message: commit.message,
      time: commit.time,
      x: width / 2 + (index % 3 - 1) * 150,
      y: 50 + index * 80
    }));

    // Draw edges (simplified - in real implementation, use parent relationships)
    const edges = [];
    for (let i = 1; i < nodes.length; i++) {
      edges.push({ source: nodes[i - 1], target: nodes[i] });
    }

    // Draw edges
    svg.selectAll('line')
      .data(edges)
      .enter()
      .append('line')
      .attr('x1', d => d.source.x)
      .attr('y1', d => d.source.y)
      .attr('x2', d => d.target.x)
      .attr('y2', d => d.target.y)
      .attr('stroke', '#4B5563')
      .attr('stroke-width', 2);

    // Draw nodes
    const nodeGroups = svg.selectAll('g')
      .data(nodes)
      .enter()
      .append('g')
      .attr('transform', d => `translate(${d.x}, ${d.y})`)
      .style('cursor', 'pointer')
      .on('click', (event, d) => setSelectedCommit(d));

    nodeGroups.append('circle')
      .attr('r', 20)
      .attr('fill', '#3B82F6')
      .attr('stroke', '#1E40AF')
      .attr('stroke-width', 2);

    nodeGroups.append('text')
      .attr('dy', 35)
      .attr('text-anchor', 'middle')
      .attr('fill', '#9CA3AF')
      .attr('font-size', '12px')
      .text(d => d.hash.substring(0, 7));

  }, [commits]);

  return (
    <div>
      <h2 className="text-xl font-semibold mb-4">Commit Graph</h2>
      <svg ref={svgRef} className="bg-gray-800 rounded-lg"></svg>
      
      {selectedCommit && (
        <div className="mt-4 p-4 bg-gray-800 rounded-lg">
          <h3 className="text-lg font-semibold mb-2">Commit Details</h3>
          <p><strong>Hash:</strong> {selectedCommit.hash}</p>
          <p><strong>Author:</strong> {selectedCommit.author}</p>
          <p><strong>Message:</strong> {selectedCommit.message}</p>
          <p><strong>Time:</strong> {new Date(selectedCommit.time * 1000).toLocaleString()}</p>
          <button
            onClick={() => setSelectedCommit(null)}
            className="mt-2 px-4 py-2 bg-gray-700 rounded hover:bg-gray-600"
          >
            Close
          </button>
        </div>
      )}
    </div>
  );
}

export default CommitGraph;
