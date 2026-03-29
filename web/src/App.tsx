import { Layout, Typography, Tabs, Spin } from 'antd';
import {
  ClockCircleOutlined,
  ApartmentOutlined,
  FunctionOutlined,
  WarningOutlined,
  BulbOutlined,
} from '@ant-design/icons';
import { useStore } from './store';
import UploadZone from './components/UploadZone';
import StatsBar from './components/StatsBar';
import TimelineView from './components/TimelineView';
import TrackView from './components/TrackView';
import MethodView from './components/MethodView';
import ErrorView from './components/ErrorView';
import DetailDrawer from './components/DetailDrawer';
import FlowView from './components/FlowView';

const { Header, Content } = Layout;

export default function App() {
  const { stats, loading, currentTab, theme, setTab, toggleTheme } = useStore();

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 24px' }}>
        <Typography.Title level={4} style={{ margin: 0, color: '#fff' }}>
          BFM Log Tool
        </Typography.Title>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <BulbOutlined
            onClick={toggleTheme}
            style={{ fontSize: 18, color: theme === 'dark' ? '#faad14' : '#1890ff', cursor: 'pointer' }}
          />
        </div>
      </Header>
      <Content style={{ padding: 16 }}>
        <Spin spinning={loading} tip="Parsing log file..." size="large">
          {!stats ? (
            <UploadZone />
          ) : (
            <>
              <StatsBar />
              <Tabs
                activeKey={currentTab}
                onChange={(key) => setTab(key as typeof currentTab)}
                style={{ marginTop: 16 }}
                items={[
                  { key: 'timeline', label: (<><ClockCircleOutlined /> Timeline</>), children: <TimelineView /> },
                  { key: 'tracks', label: (<><ApartmentOutlined /> Track Chains</>), children: <TrackView /> },
                  { key: 'flow', label: (<><ApartmentOutlined /> Flow</>), children: <FlowView /> },
                  { key: 'methods', label: (<><FunctionOutlined /> Methods</>), children: <MethodView /> },
                  { key: 'errors', label: (<><WarningOutlined /> Errors</>), children: <ErrorView /> },
                ]}
              />
            </>
          )}
        </Spin>
        <DetailDrawer />
      </Content>
    </Layout>
  );
}
