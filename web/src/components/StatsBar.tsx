import { Row, Col, Card, Statistic } from 'antd';
import {
  FileTextOutlined,
  ApartmentOutlined,
  FunctionOutlined,
  WarningOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import { useStore } from '../store';

export default function StatsBar() {
  const stats = useStore((s) => s.stats);
  if (!stats) return null;

  const fmt = (iso?: string) => {
    if (!iso) return '-';
    return new Date(iso).toLocaleString();
  };

  return (
    <Row gutter={[12, 12]}>
      <Col span={4}>
        <Card size="small">
          <Statistic title="Total Lines" value={stats.totalLines} prefix={<FileTextOutlined />} />
        </Card>
      </Col>
      <Col span={4}>
        <Card size="small">
          <Statistic title="Track Groups" value={stats.trackCount} prefix={<ApartmentOutlined />} />
        </Card>
      </Col>
      <Col span={4}>
        <Card size="small">
          <Statistic title="Methods" value={stats.methodCount} prefix={<FunctionOutlined />} />
        </Card>
      </Col>
      <Col span={4}>
        <Card size="small">
          <Statistic
            title="Errors / Warnings"
            value={stats.errorCount + stats.warnCount}
            prefix={<WarningOutlined />}
            valueStyle={stats.errorCount > 0 ? { color: '#cf1322' } : undefined}
          />
        </Card>
      </Col>
      <Col span={8}>
        <Card size="small">
          <Statistic
            title="Time Range"
            value={`${fmt(stats.timeStart)} ~ ${fmt(stats.timeEnd)}`}
            prefix={<ClockCircleOutlined />}
            valueStyle={{ fontSize: 13 }}
          />
        </Card>
      </Col>
    </Row>
  );
}
