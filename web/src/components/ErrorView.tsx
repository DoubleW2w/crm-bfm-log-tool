import { List, Tag, Typography, Pagination } from 'antd';
import { useStore } from '../store';

const { Text } = Typography;

export default function ErrorView() {
  const { errors, errorsTotal, errorsPage, fetchErrors, showDetail } = useStore();

  return (
    <div>
      <div style={{ marginBottom: 8 }}>
        <Text type="secondary">{errorsTotal} error/warning entries</Text>
      </div>
      <List
        bordered
        dataSource={errors}
        style={{ maxHeight: 550, overflow: 'auto' }}
        renderItem={(entry) => (
          <List.Item
            onClick={() => showDetail(entry)}
            style={{
              cursor: 'pointer',
              padding: '8px 12px',
              borderLeft: entry.level === 'ERROR' ? '3px solid #cf1322' : '3px solid #fa8c16',
            }}
          >
            <div style={{ width: '100%' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 }}>
                <Tag color={entry.level === 'ERROR' ? 'red' : 'orange'}>{entry.level}</Tag>
                <Text type="secondary" style={{ fontSize: 12 }}>
                  Line {entry.lineNumber} | {new Date(entry.timestamp).toLocaleTimeString()}
                </Text>
                <Text type="secondary" style={{ fontSize: 11 }}>{entry.className}</Text>
              </div>
              <div style={{ fontSize: 12, wordBreak: 'break-word' }}>
                {entry.message.length > 300 ? entry.message.slice(0, 300) + '...' : entry.message}
              </div>
            </div>
          </List.Item>
        )}
      />
      <div style={{ textAlign: 'center', marginTop: 12 }}>
        <Pagination
          current={errorsPage}
          total={errorsTotal}
          pageSize={100}
          onChange={(p) => fetchErrors(p)}
          showSizeChanger={false}
        />
      </div>
    </div>
  );
}
