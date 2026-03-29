import { List, Tag, Typography } from 'antd';
import { useStore } from '../store';

const { Text } = Typography;

export default function TrackView() {
  const {
    trackGroups, selectedTrack, trackEntries, trackEntriesTotal,
    selectTrack, showDetail,
  } = useStore();

  return (
    <div style={{ display: 'flex', gap: 16 }}>
      <div style={{ width: '33%', flexShrink: 0 }}>
        <List
          bordered
          dataSource={trackGroups}
          style={{ maxHeight: 600, overflow: 'auto' }}
          renderItem={(group) => (
            <List.Item
              onClick={() => selectTrack(group.trackId)}
              style={{
                cursor: 'pointer',
                background: selectedTrack === group.trackId ? 'var(--ant-color-primary-bg)' : undefined,
                padding: '8px 12px',
              }}
            >
              <div style={{ width: '100%' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <Text strong ellipsis style={{ maxWidth: 180 }}>
                    {group.trackId || '(empty)'}
                  </Text>
                  <Text type="secondary" style={{ fontSize: 12 }}>{group.entryCount} entries</Text>
                </div>
                <div style={{ fontSize: 11, color: '#888', marginTop: 2 }}>
                  {group.durationMs >= 1000
                    ? `${(group.durationMs / 1000).toFixed(1)}s`
                    : `${group.durationMs}ms`}
                  {group.hasError && <Tag color="red" style={{ marginLeft: 4 }}>ERROR</Tag>}
                  {group.hasWarn && <Tag color="orange" style={{ marginLeft: 4 }}>WARN</Tag>}
                </div>
                {group.methods && group.methods.length > 0 && (
                  <div style={{ marginTop: 4, display: 'flex', flexWrap: 'wrap', gap: 2 }}>
                    {group.methods.map((m) => (
                      <Tag key={m} style={{ fontSize: 10 }}>{m}</Tag>
                    ))}
                  </div>
                )}
              </div>
            </List.Item>
          )}
        />
      </div>
      <div style={{ flex: 1, minWidth: 0 }}>
        {selectedTrack ? (
          <>
            <div style={{ marginBottom: 8 }}>
              <Text strong>Track: {selectedTrack}</Text>
              <Text type="secondary" style={{ marginLeft: 12 }}>
                {trackEntriesTotal} entries
              </Text>
            </div>
            <List
              bordered
              dataSource={trackEntries}
              style={{ maxHeight: 540, overflow: 'auto' }}
              renderItem={(entry) => (
                <List.Item
                  onClick={() => showDetail(entry)}
                  style={{ cursor: 'pointer', padding: '6px 12px', fontSize: 12 }}
                >
                  <div style={{ width: '100%', display: 'flex', alignItems: 'center', gap: 8 }}>
                    <Tag color={entry.stage === 'begin' ? 'green' : entry.stage === 'end' ? 'blue' : 'default'} style={{ width: 70, textAlign: 'center' }}>
                      {entry.stage}
                    </Tag>
                    <Tag color="purple">{entry.actionType}</Tag>
                    <Text ellipsis style={{ flex: 1, maxWidth: 200 }}>
                      {entry.actionName || '-'}
                    </Text>
                    <Text type="secondary">
                      {new Date(entry.timestamp).toLocaleTimeString()}
                    </Text>
                    {entry.costTime > 0 && (
                      <Text style={{ color: entry.costTime > 1000 ? '#cf1322' : '#52c41a' }}>
                        {entry.costTime}ms
                      </Text>
                    )}
                  </div>
                </List.Item>
              )}
            />
          </>
        ) : (
          <div style={{ textAlign: 'center', padding: 40, color: '#888' }}>
            Select a track group from the left panel
          </div>
        )}
      </div>
    </div>
  );
}
