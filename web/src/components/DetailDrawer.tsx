import { Drawer, Descriptions, Tag, Typography, Divider } from 'antd';
import { useStore } from '../store';

const { Text, Paragraph } = Typography;

export default function DetailDrawer() {
  const { detailOpen, selectedEntry, closeDetail } = useStore();

  if (!selectedEntry) return null;

  return (
    <Drawer
      title={`Line ${selectedEntry.lineNumber} — ${selectedEntry.level}`}
      open={detailOpen}
      onClose={closeDetail}
      width={640}
    >
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="Level">
          <Tag color={selectedEntry.level === 'ERROR' ? 'red' : selectedEntry.level === 'WARN' ? 'orange' : selectedEntry.level === 'INFO' ? 'blue' : 'default'}>
            {selectedEntry.level}
          </Tag>
        </Descriptions.Item>
        <Descriptions.Item label="Timestamp">{new Date(selectedEntry.timestamp).toLocaleString()}</Descriptions.Item>
        <Descriptions.Item label="Class">{selectedEntry.className}</Descriptions.Item>
        <Descriptions.Item label="Line#">{selectedEntry.lineNumber}</Descriptions.Item>
        {selectedEntry.isTracked && (
          <>
            <Descriptions.Item label="Track ID">{selectedEntry.trackId}</Descriptions.Item>
            <Descriptions.Item label="Track Group">{selectedEntry.trackGroup}</Descriptions.Item>
            <Descriptions.Item label="Action Type">{selectedEntry.actionType}</Descriptions.Item>
            <Descriptions.Item label="Action Name">{selectedEntry.actionName}</Descriptions.Item>
            <Descriptions.Item label="Stage">{selectedEntry.stage}</Descriptions.Item>
          </>
        )}
        {selectedEntry.hasPerfData && (
          <Descriptions.Item label="Performance">
            <div>
              <Text>Cost: <Text strong>{selectedEntry.costTime}ms</Text></Text><br />
              <Text type="secondary">Memory: {formatBytes(selectedEntry.totalMemory)} total, {formatBytes(selectedEntry.freeMemory)} free</Text>
            </div>
          </Descriptions.Item>
        )}
      </Descriptions>

      <Divider>Message</Divider>
      <Paragraph style={{ fontSize: 12, fontFamily: 'monospace', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
        {selectedEntry.message}
      </Paragraph>

      {selectedEntry.businessData && (
        <>
          <Divider>Business Data</Divider>
          <Paragraph
            style={{ fontSize: 11, fontFamily: 'monospace', whiteSpace: 'pre-wrap', wordBreak: 'break-all', maxHeight: 400, overflow: 'auto' }}
          >
            {selectedEntry.businessData.length > 10000
              ? selectedEntry.businessData.slice(0, 10000) + '\n...(truncated)'
              : selectedEntry.businessData}
          </Paragraph>
        </>
      )}

      <Divider>Raw Line</Divider>
      <Paragraph
        copyable
        style={{ fontSize: 11, fontFamily: 'monospace', whiteSpace: 'pre-wrap', wordBreak: 'break-all', maxHeight: 200, overflow: 'auto' }}
      >
        {selectedEntry.rawLine}
      </Paragraph>
    </Drawer>
  );
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(1024));
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i];
}
