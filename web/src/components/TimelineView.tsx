import { useRef, useEffect } from 'react';
import { Input, Select, Tag, Pagination } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import { useStore } from '../store';

const levelColor: Record<string, string> = {
  ERROR: 'red',
  WARN: 'orange',
  INFO: 'blue',
  DEBUG: 'default',
};

function TimelineRow({ entry, onClick }: { entry: any; onClick: () => void }) {
  return (
    <div
      onClick={onClick}
      style={{
        display: 'flex',
        alignItems: 'center',
        padding: '4px 8px',
        borderBottom: '1px solid var(--ant-color-border)',
        cursor: 'pointer',
        fontSize: 12,
      }}
    >
      <span style={{ width: 60, flexShrink: 0, color: '#888' }}>{entry.lineNumber}</span>
      <Tag color={levelColor[entry.level]} style={{ width: 52, textAlign: 'center', flexShrink: 0 }}>
        {entry.level}
      </Tag>
      <span style={{ width: 160, flexShrink: 0, color: '#888' }}>
        {new Date(entry.timestamp).toLocaleTimeString()}
      </span>
      <span
        style={{ width: 280, flexShrink: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
        title={entry.className}
      >
        {entry.className}
      </span>
      <span
        style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
        title={entry.message}
      >
        {entry.isTracked && <Tag color="purple" style={{ marginRight: 4 }}>{entry.actionType}</Tag>}
        {entry.message}
      </span>
      {entry.costTime > 0 && (
        <span style={{ width: 80, textAlign: 'right', flexShrink: 0, color: entry.costTime > 1000 ? '#cf1322' : '#52c41a' }}>
          {entry.costTime}ms
        </span>
      )}
    </div>
  );
}

export default function TimelineView() {
  const { logs, logsTotal, logsPage, fetchLogs, setLogsFilter, stats } = useStore();
  const containerRef = useRef<HTMLDivElement>(null);

  const pageSize = 100;
  const totalPages = Math.ceil(logsTotal / pageSize);

  if (!stats) return null;

  return (
    <div>
      <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
        <Select
          placeholder="Level"
          allowClear
          style={{ width: 120 }}
          onChange={(v) => setLogsFilter(v || '', useStore.getState().logsSearch)}
          options={[
            { label: 'ERROR', value: 'ERROR' },
            { label: 'WARN', value: 'WARN' },
            { label: 'INFO', value: 'INFO' },
            { label: 'DEBUG', value: 'DEBUG' },
          ]}
        />
        <Input.Search
          placeholder="Search messages..."
          allowClear
          style={{ width: 300 }}
          onSearch={(v) => setLogsFilter(useStore.getState().logsLevel, v)}
          prefix={<SearchOutlined />}
        />
        <span style={{ lineHeight: '32px', color: '#888' }}>
          {logsTotal} entries
        </span>
      </div>

      <div style={{ border: '1px solid var(--ant-color-border)', borderRadius: 6 }}>
        <div style={{
          display: 'flex', padding: '6px 8px', fontWeight: 600, fontSize: 12,
          borderBottom: '2px solid var(--ant-color-border)',
          background: 'var(--ant-color-bg-container)',
        }}>
          <span style={{ width: 60 }}>Line#</span>
          <span style={{ width: 52 }}>Level</span>
          <span style={{ width: 160 }}>Time</span>
          <span style={{ width: 280 }}>Class</span>
          <span style={{ flex: 1 }}>Message</span>
          <span style={{ width: 80, textAlign: 'right' }}>Cost</span>
        </div>
        <div ref={containerRef} style={{ height: 500, overflow: 'auto' }}>
          {logs.map((entry) => (
            <TimelineRow
              key={entry.id}
              entry={entry}
              onClick={() => useStore.getState().showDetail(entry)}
            />
          ))}
        </div>
      </div>

      {totalPages > 1 && (
        <div style={{ textAlign: 'center', marginTop: 12 }}>
          <Pagination
            current={logsPage}
            total={logsTotal}
            pageSize={pageSize}
            onChange={(p) => fetchLogs(p)}
            showSizeChanger={false}
          />
        </div>
      )}
    </div>
  );
}
