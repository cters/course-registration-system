# Vue.js to Next.js Migration Guide

## Component Conversion Examples

### 1. Basic Vue Component → React Component

#### Vue Component (Original)
```vue
<template>
  <div class="workflow-bpmn-modeler">
    <bpmn-modeler
      ref="refNode"
      :xml="xml"
      :users="users"
      :groups="groups"
      :categorys="categorys"
      :is-view="isView"
    />
  </div>
</template>

<script>
import bpmnModeler from '../package/index'
export default {
  name: 'WorkflowBpmnModeler',
  components: {
    bpmnModeler
  },
  data() {
    return {
      xml: '',
      users: [],
      groups: [],
      categorys: [],
      isView: false
    }
  },
  mounted() {
    window.addEventListener('message', event => {
      this.set(event.data)
    })
  },
  methods: {
    set(eventData) {
      this.xml = eventData.xml
      this.users = eventData.users ?? []
      this.groups = eventData.groups ?? []
      this.categorys = eventData.categorys ?? []
      this.isView = eventData.isView ?? false
    }
  }
}
</script>
```

#### React Component (Converted)
```tsx
import React, { useState, useEffect, useRef } from 'react';
import { Layout } from 'antd';
import BpmnModeler from './BpmnModeler';

interface WorkflowBpmnModelerProps {
  xml?: string;
  users?: Array<{name: string, id: string}>;
  groups?: Array<{name: string, id: string}>;
  categorys?: Array<{name: string, id: string}>;
  isView?: boolean;
}

const WorkflowBpmnModeler: React.FC<WorkflowBpmnModelerProps> = ({
  xml: initialXml = '',
  users: initialUsers = [],
  groups: initialGroups = [],
  categorys: initialCategorys = [],
  isView: initialIsView = false
}) => {
  const [xml, setXml] = useState(initialXml);
  const [users, setUsers] = useState(initialUsers);
  const [groups, setGroups] = useState(initialGroups);
  const [categorys, setCategorys] = useState(initialCategorys);
  const [isView, setIsView] = useState(initialIsView);
  const refNode = useRef(null);

  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      setData(event.data);
    };

    window.addEventListener('message', handleMessage);
    
    return () => {
      window.removeEventListener('message', handleMessage);
    };
  }, []);

  const setData = (eventData: any) => {
    setXml(eventData.xml || '');
    setUsers(eventData.users ?? []);
    setGroups(eventData.groups ?? []);
    setCategorys(eventData.categorys ?? []);
    setIsView(eventData.isView ?? false);
  };

  return (
    <div className="workflow-bpmn-modeler">
      <BpmnModeler
        ref={refNode}
        xml={xml}
        users={users}
        groups={groups}
        categorys={categorys}
        isView={isView}
      />
    </div>
  );
};

export default WorkflowBpmnModeler;
```

### 2. Element UI → Ant Design Conversion

#### Vue Element UI
```vue
<template>
  <el-container style="height: 100%">
    <el-header style="border-bottom: 1px solid rgb(218 218 218);height: auto;">
      <div style="display: flex; padding: 10px 0px; justify-content: space-between;">
        <div>
          <el-upload action="" :before-upload="openBpmn" style="margin-right: 10px; display:inline-block;">
            <el-tooltip effect="dark" content="加载xml" placement="bottom">
              <el-button size="mini" icon="el-icon-folder-opened" />
            </el-tooltip>
          </el-upload>
          <el-tooltip effect="dark" content="新建" placement="bottom">
            <el-button size="mini" icon="el-icon-circle-plus" @click="newDiagram" />
          </el-tooltip>
        </div>
        <div>
          <el-button size="mini" icon="el-icon-download" @click="saveXML(true)">下载xml</el-button>
          <el-button size="mini" icon="el-icon-picture" @click="saveImg('svg', true)">下载svg</el-button>
          <el-button size="mini" type="primary" @click="save">保存模型</el-button>
        </div>
      </div>
    </el-header>
    <el-container style="align-items: stretch">
      <el-main style="padding: 0;">
        <div ref="canvas" class="canvas" />
      </el-main>
      <el-aside style="width: 400px; min-height: 650px; background-color: #f0f2f5">
        <panel v-if="modeler" :modeler="modeler" :users="users" :groups="groups" :categorys="categorys" />
      </el-aside>
    </el-container>
  </el-container>
</template>
```

#### React Ant Design
```tsx
import React, { useRef } from 'react';
import { Layout, Button, Tooltip, Upload } from 'antd';
import { FolderOpenOutlined, PlusOutlined, DownloadOutlined, PictureOutlined, SaveOutlined } from '@ant-design/icons';
import Panel from './Panel';

const { Header, Content, Sider } = Layout;

interface BpmnModelerProps {
  modeler: any;
  users: Array<{name: string, id: string}>;
  groups: Array<{name: string, id: string}>;
  categorys: Array<{name: string, id: string}>;
  onNewDiagram: () => void;
  onSaveXML: (download: boolean) => void;
  onSaveImg: (type: string, download: boolean) => void;
  onSave: () => void;
  onOpenBpmn: (file: File) => void;
}

const BpmnModeler: React.FC<BpmnModelerProps> = ({
  modeler,
  users,
  groups,
  categorys,
  onNewDiagram,
  onSaveXML,
  onSaveImg,
  onSave,
  onOpenBpmn
}) => {
  const canvasRef = useRef<HTMLDivElement>(null);

  const handleUpload = (file: File) => {
    onOpenBpmn(file);
    return false; // Prevent default upload behavior
  };

  return (
    <Layout style={{ height: '100%' }}>
      <Header style={{ borderBottom: '1px solid rgb(218 218 218)', height: 'auto' }}>
        <div style={{ display: 'flex', padding: '10px 0px', justifyContent: 'space-between' }}>
          <div>
            <Upload beforeUpload={handleUpload} style={{ marginRight: '10px', display: 'inline-block' }}>
              <Tooltip title="加载xml" placement="bottom">
                <Button size="small" icon={<FolderOpenOutlined />} />
              </Tooltip>
            </Upload>
            <Tooltip title="新建" placement="bottom">
              <Button size="small" icon={<PlusOutlined />} onClick={onNewDiagram} />
            </Tooltip>
          </div>
          <div>
            <Button size="small" icon={<DownloadOutlined />} onClick={() => onSaveXML(true)}>
              下载xml
            </Button>
            <Button size="small" icon={<PictureOutlined />} onClick={() => onSaveImg('svg', true)}>
              下载svg
            </Button>
            <Button size="small" type="primary" icon={<SaveOutlined />} onClick={onSave}>
              保存模型
            </Button>
          </div>
        </div>
      </Header>
      <Layout style={{ alignItems: 'stretch' }}>
        <Content style={{ padding: 0 }}>
          <div ref={canvasRef} className="canvas" />
        </Content>
        <Sider width={400} style={{ minHeight: '650px', backgroundColor: '#f0f2f5' }}>
          {modeler && (
            <Panel 
              modeler={modeler} 
              users={users} 
              groups={groups} 
              categorys={categorys} 
            />
          )}
        </Sider>
      </Layout>
    </Layout>
  );
};

export default BpmnModeler;
```

### 3. Vue Lifecycle → React Hooks

#### Vue Lifecycle
```javascript
export default {
  mounted() {
    this.modeler = new Modeler({
      container: this.$refs.canvas,
      // ... config
    });
    
    if (!this.xml) {
      this.newDiagram();
    } else {
      this.createNewDiagram(this.xml);
    }
  },
  watch: {
    xml: function(val) {
      if (val) {
        this.createNewDiagram(val);
      }
    }
  }
}
```

#### React Hooks
```tsx
import React, { useEffect, useRef, useState } from 'react';
import Modeler from 'bpmn-js/lib/Modeler';

const BpmnEditor: React.FC<{xml: string}> = ({ xml }) => {
  const canvasRef = useRef<HTMLDivElement>(null);
  const [modeler, setModeler] = useState<Modeler | null>(null);

  useEffect(() => {
    if (canvasRef.current) {
      const modelerInstance = new Modeler({
        container: canvasRef.current,
        // ... config
      });
      
      setModeler(modelerInstance);

      if (!xml) {
        newDiagram();
      } else {
        createNewDiagram(xml);
      }
    }

    return () => {
      if (modeler) {
        modeler.destroy();
      }
    };
  }, []);

  useEffect(() => {
    if (xml && modeler) {
      createNewDiagram(xml);
    }
  }, [xml, modeler]);

  const newDiagram = () => {
    // Implementation
  };

  const createNewDiagram = (data: string) => {
    // Implementation
  };

  return <div ref={canvasRef} className="canvas" />;
};
```

## Key Conversion Patterns

### 1. Props and State
- Vue `props` → React `props` (with TypeScript interfaces)
- Vue `data()` → React `useState()`
- Vue `computed` → React `useMemo()`
- Vue `watch` → React `useEffect()`

### 2. Event Handling
- Vue `@click` → React `onClick`
- Vue `@change` → React `onChange`
- Vue `$emit` → React callback props

### 3. Template Directives
- Vue `v-if` → React conditional rendering `{condition && <Component />}`
- Vue `v-for` → React `map()` function
- Vue `v-model` → React controlled components

### 4. Refs
- Vue `$refs` → React `useRef()`

### 5. Lifecycle
- Vue `mounted` → React `useEffect(() => {}, [])`
- Vue `beforeDestroy` → React `useEffect(() => { return cleanup }, [])`
