import { Upload, Typography } from 'antd';
import { InboxOutlined } from '@ant-design/icons';
import { useStore } from '../store';

const { Dragger } = Upload;
const { Text } = Typography;

export default function UploadZone() {
  const uploadFile = useStore((s) => s.uploadFile);

  return (
    <div style={{ maxWidth: 600, margin: '80px auto' }}>
      <Dragger
        accept=".log,.txt"
        showUploadList={false}
        beforeUpload={(file) => {
          uploadFile(file);
          return false;
        }}
      >
        <p className="ant-upload-drag-icon">
          <InboxOutlined style={{ fontSize: 48 }} />
        </p>
        <p className="ant-upload-text">Click or drag BFM log file here</p>
        <p className="ant-upload-hint">
          <Text type="secondary">Supports .log and .txt files</Text>
        </p>
      </Dragger>
    </div>
  );
}
