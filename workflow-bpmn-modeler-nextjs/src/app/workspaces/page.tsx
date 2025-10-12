'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { 
  SearchOutlined, 
  PlusOutlined, 
  UserOutlined, 
  AppstoreOutlined,
  FilterOutlined,
  MoreOutlined
} from '@ant-design/icons';
import { Input, Button, Card, Badge, Avatar, Space, Row, Col, Tabs } from 'antd';
import ModelManager from '@/components/ModelManager';

const { Search } = Input;

interface Workspace {
  id: string;
  name: string;
  description?: string;
  isPublic: boolean;
  isDefault: boolean;
  createdAt: string;
  updatedAt: string;
  appCount: number;
  memberCount: number;
}

export default function WorkspacesDashboard() {
  const router = useRouter();
  const [searchValue, setSearchValue] = useState('');
  const [filterValue, setFilterValue] = useState('');

  // Mock workspace data
  const mockWorkspaces: Workspace[] = [
    {
      id: '1',
      name: 'My workspace',
      description: 'Personal workspace for BPMN designs',
      isPublic: true,
      isDefault: true,
      createdAt: '2024-01-15',
      updatedAt: '2024-01-20',
      appCount: 3,
      memberCount: 1
    },
    {
      id: '2',
      name: 'Team Collaboration',
      description: 'Shared workspace for team projects',
      isPublic: true,
      isDefault: false,
      createdAt: '2024-01-10',
      updatedAt: '2024-01-18',
      appCount: 7,
      memberCount: 5
    },
    {
      id: '3',
      name: 'Client Projects',
      description: 'Workspace for client-specific workflows',
      isPublic: false,
      isDefault: false,
      createdAt: '2024-01-05',
      updatedAt: '2024-01-16',
      appCount: 12,
      memberCount: 3
    },
    {
      id: '4',
      name: 'Research & Development',
      description: 'Experimental workflows and prototypes',
      isPublic: false,
      isDefault: false,
      createdAt: '2024-01-01',
      updatedAt: '2024-01-14',
      appCount: 5,
      memberCount: 2
    },
    {
      id: '5',
      name: 'Production Workflows',
      description: 'Live production business processes',
      isPublic: true,
      isDefault: false,
      createdAt: '2023-12-20',
      updatedAt: '2024-01-12',
      appCount: 15,
      memberCount: 8
    }
  ];

  const handleCreateWorkspace = () => {
    console.log('Create new workspace');
  };

  const handleWorkspaceMenu = (workspaceId: string) => {
    console.log(`Workspace menu for ${workspaceId}`);
  };

  const handleWorkspaceClick = (workspaceId: string) => {
    console.log(`Navigate to workspace ${workspaceId}`);
    router.push(`/workspaces/${workspaceId}`);
  };

  return (
    <div style={{ 
      minHeight: '100vh', 
      backgroundColor: '#ffffff',
      padding: '24px'
    }}>
      <Tabs defaultActiveKey="workspaces" size="large">
        <Tabs.TabPane tab="Workspaces" key="workspaces">
      {/* Header Section */}
      <div style={{ 
        display: 'flex', 
        alignItems: 'center', 
        justifyContent: 'space-between',
        marginBottom: '32px'
      }}>
        {/* Left: Logo and Section */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '24px' }}>
          {/* HCMUT Design Logo */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <div style={{
              width: '32px',
              height: '32px',
              backgroundColor: '#ff4d4f',
              borderRadius: '4px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
              fontSize: '16px',
              fontWeight: 'bold'
            }}>
              ↑
            </div>
            <span style={{ 
              fontSize: '18px', 
              fontWeight: '600',
              color: '#262626'
            }}>
             HCMUT 
            </span>
          </div>

          {/* Workspaces Section Indicator */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <AppstoreOutlined style={{ fontSize: '16px', color: '#8c8c8c' }} />
            <span style={{ fontSize: '16px', color: '#8c8c8c' }}>Workspaces</span>
          </div>
        </div>

        {/* Center: Search Bar */}
        <div style={{ flex: 1, maxWidth: '400px', margin: '0 32px' }}>
          <Search
            placeholder="Search for apps, models and more"
            value={searchValue}
            onChange={(e) => setSearchValue(e.target.value)}
            style={{ width: '100%' }}
            prefix={<SearchOutlined style={{ color: '#8c8c8c' }} />}
            suffix={
              <span style={{ 
                fontSize: '12px', 
                color: '#8c8c8c',
                backgroundColor: '#f5f5f5',
                padding: '2px 6px',
                borderRadius: '4px'
              }}>
                Ctrl + K
              </span>
            }
          />
        </div>

        {/* Right: User Profile */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <Avatar 
            icon={<UserOutlined />} 
            style={{ 
              backgroundColor: '#f0f0f0',
              color: '#8c8c8c'
            }}
          />
        </div>
      </div>

      {/* Filter & Control Section */}
      <div style={{ 
        marginBottom: '32px',
        display: 'flex',
        justifyContent: 'center',
        width: '100%'
      }}>
        <div style={{ 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'center',
          gap: '16px',
          width: 'auto'
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <FilterOutlined style={{ color: '#8c8c8c' }} />
            <Input
              placeholder="Filter by name"
              value={filterValue}
              onChange={(e) => setFilterValue(e.target.value)}
              style={{ width: '200px' }}
              size="small"
            />
          </div>
          <Button 
            type="primary" 
            icon={<PlusOutlined />}
            onClick={handleCreateWorkspace}
            style={{
              backgroundColor: '#ff4d4f',
              borderColor: '#ff4d4f',
              borderRadius: '20px',
              height: '32px',
              paddingLeft: '16px',
              paddingRight: '16px'
            }}
          >
            Create
          </Button>
        </div>
      </div>

      {/* Main Content: Workspace Cards Grid */}
      <Row gutter={[24, 24]}>
        {/* Workspace Cards */}
        {mockWorkspaces.map((workspace) => (
          <Col xs={24} sm={12} md={8} lg={6} key={workspace.id}>
            <Card
              hoverable
              onClick={() => handleWorkspaceClick(workspace.id)}
              style={{
                borderRadius: '12px',
                border: '1px solid #f0f0f0',
                height: '200px',
                position: 'relative'
              }}
              bodyStyle={{
                padding: '20px',
                height: '100%',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'center'
              }}
            >
              {/* Three-dot menu */}
              <div 
                style={{
                  position: 'absolute',
                  top: '12px',
                  right: '12px',
                  cursor: 'pointer',
                  padding: '4px'
                }}
                onClick={(e) => {
                  e.stopPropagation();
                  handleWorkspaceMenu(workspace.id);
                }}
              >
                <MoreOutlined style={{ color: '#8c8c8c' }} />
              </div>

              {/* Icon */}
              <div style={{
                width: '48px',
                height: '48px',
                backgroundColor: workspace.isDefault ? '#1890ff' : '#52c41a',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                marginBottom: '16px'
              }}>
                <AppstoreOutlined style={{ fontSize: '24px', color: 'white' }} />
              </div>

              {/* Title */}
              <h3 style={{ 
                margin: '0 0 12px 0', 
                fontSize: '16px',
                fontWeight: '500',
                textAlign: 'center'
              }}>
                {workspace.name}
              </h3>

              {/* Badges */}
              <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', justifyContent: 'center' }}>
                {workspace.isPublic && (
                  <Badge 
                    count="Public" 
                    style={{ 
                      backgroundColor: '#f0f0f0',
                      color: '#8c8c8c',
                      fontSize: '12px',
                      padding: '2px 8px',
                      borderRadius: '12px'
                    }}
                  />
                )}
                {workspace.isDefault && (
                  <Badge 
                    count="Default" 
                    style={{ 
                      backgroundColor: '#f0f0f0',
                      color: '#8c8c8c',
                      fontSize: '12px',
                      padding: '2px 8px',
                      borderRadius: '12px'
                    }}
                  />
                )}
              </div>

              {/* Stats */}
              <div style={{ 
                marginTop: '8px',
                fontSize: '12px',
                color: '#8c8c8c',
                textAlign: 'center'
              }}>
                {workspace.appCount} apps • {workspace.memberCount} members
              </div>
            </Card>
          </Col>
        ))}

        {/* Add New Workspace Card */}
        <Col xs={24} sm={12} md={8} lg={6}>
          <Card
            hoverable
            onClick={handleCreateWorkspace}
            style={{
              borderRadius: '12px',
              border: '2px dashed #d9d9d9',
              height: '200px',
              backgroundColor: '#fafafa'
            }}
            bodyStyle={{
              padding: '20px',
              height: '100%',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center'
            }}
          >
            {/* Plus Icon */}
            <div style={{
              width: '48px',
              height: '48px',
              backgroundColor: '#f0f0f0',
              borderRadius: '50%',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              marginBottom: '16px'
            }}>
              <PlusOutlined style={{ fontSize: '24px', color: '#8c8c8c' }} />
            </div>

            {/* Text */}
            <span style={{ 
              fontSize: '14px',
              color: '#8c8c8c',
              textAlign: 'center'
            }}>
              Create new workspace
            </span>
          </Card>
        </Col>
      </Row>
        </Tabs.TabPane>
        
        <Tabs.TabPane tab="Models" key="models">
          <ModelManager />
        </Tabs.TabPane>
      </Tabs>
    </div>
  );
}
