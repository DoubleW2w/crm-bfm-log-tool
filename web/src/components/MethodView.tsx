import { Row, Col, List, Tag, Typography, Table } from 'antd';
import { useStore } from '../store';

const { Text } = Typography;

export default function MethodView() {
  const { methods, selectedMethod, methodEntries, methodEntriesTotal, selectMethod, showDetail } = useStore();

  const columns = [
    { title: 'Method', dataIndex: 'name', key: 'name', width: 200 },
    { title: 'Calls', dataIndex: 'callCount', key: 'callCount', width: 80, sorter: (a: any, b: any) => a.callCount - b.callCount },
    { title: 'Min (ms)', dataIndex: 'minCostMs', key: 'minCostMs', width: 90 },
    { title: 'Max (ms)', dataIndex: 'maxCostMs', key: 'maxCostMs', width: 90, sorter: (a: any, b: any) => a.maxCostMs - b.maxCostMs },
    { title: 'Avg (ms)', dataIndex: 'avgCostMs', key: 'avgCostMs', width: 90 },
    {
      title: '', key: 'action', width: 80,
      render: (_: any, record: any) => (
        <a onClick={() => selectMethod(record.name)}>View Calls</a>
      ),
    },
  ];

  return (
    <Row gutter={16}>
      <Col span={selectedMethod ? 12 : 24}>
        <Table
          dataSource={methods}
          columns={columns}
          rowKey="name"
          size="small"
          pagination={false}
          onRow={(record) => ({
            onClick: () => selectMethod(record.name),
            style: { cursor: 'pointer', background: selectedMethod === record.name ? 'var(--ant-color-primary-bg)' : undefined },
          })}
        />
      </Col>
      {selectedMethod && (
        <Col span={12}>
          <div style={{ marginBottom: 8 }}>
            <Text strong>{selectedMethod}</Text>
            <Text type="secondary" style={{ marginLeft: 12 }}>{methodEntriesTotal} calls</Text>
          </div>
          <List
            bordered
            dataSource={methodEntries}
            style={{ maxHeight: 500, overflow: 'auto' }}
            renderItem={(entry) => (
              <List.Item
                onClick={() => showDetail(entry)}
                style={{ cursor: 'pointer', padding: '6px 12px', fontSize: 12 }}
              >
                <div style={{ width: '100%', display: 'flex', alignItems: 'center', gap: 8 }}>
                  <Tag color={entry.stage === 'begin' ? 'green' : entry.stage === 'end' ? 'blue' : 'default'}>
                    {entry.stage}
                  </Tag>
                  <Text type="secondary">{new Date(entry.timestamp).toLocaleTimeString()}</Text>
                  <Text ellipsis style={{ flex: 1 }}>{entry.trackId}</Text>
                  {entry.costTime > 0 && (
                    <Text style={{ color: entry.costTime > 1000 ? '#cf1322' : '#52c41a' }}>
                      {entry.costTime}ms
                    </Text>
                  )}
                </div>
              </List.Item>
            )}
          />
        </Col>
      )}
    </Row>
  );
}
