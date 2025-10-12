'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { 
  SearchOutlined, 
  PlusOutlined, 
  UserOutlined, 
  DownOutlined,
  FilterOutlined,
  MoreOutlined
} from '@ant-design/icons';
import { Input, Button, Card, Avatar, Space, Row, Col, Dropdown, Menu } from 'antd';

const { Search } = Input;

export default function WorkspaceDetailPage({ params }: { params: { workspaceId: string } }) {
  const router = useRouter();
  const [searchValue, setSearchValue] = useState('');
  const [filterValue, setFilterValue] = useState('');
  const [activeTab, setActiveTab] = useState('apps');

  const handleCreateApp = () => {
    console.log('Create new app');
  };

  const handleAppMenu = (appName: string) => {
    console.log(`Menu for ${appName}`);
  };

  const handleAppClick = (appId: string) => {
    console.log(`Navigate to app ${appId}`);
    router.push(`/workspaces/${params.workspaceId}/${appId}`);
  };

  const workspaceMenu = (
    <Menu>
      <Menu.Item key="set-default">Set as default</Menu.Item>
    </Menu>
  );

  const appMenu = (appName: string) => (
    <Menu>
      <Menu.Item key="edit">Edit</Menu.Item>
      <Menu.Item key="duplicate">Duplicate</Menu.Item>
      <Menu.Item key="delete">Delete</Menu.Item>
    </Menu>
  );

  return (
    <div style={{ 
      minHeight: '100vh', 
      backgroundColor: '#ffffff',
      padding: '24px'
    }}>
      {/* Header Section */}
      <div style={{ 
        display: 'flex', 
        alignItems: 'center', 
        justifyContent: 'space-between',
        marginBottom: '32px'
      }}>
        {/* Left: Logo and Breadcrumbs */}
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

          {/* Breadcrumb Navigation */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span style={{ fontSize: '14px', color: '#8c8c8c' }}>Workspaces</span>
            <span style={{ fontSize: '14px', color: '#8c8c8c' }}>→</span>
            <Dropdown overlay={workspaceMenu} trigger={['click']}>
              <div style={{ 
                display: 'flex', 
                alignItems: 'center', 
                gap: '4px',
                cursor: 'pointer',
                padding: '4px 8px',
                borderRadius: '4px',
                backgroundColor: '#f5f5f5'
              }}>
                <span style={{ fontSize: '14px', color: '#262626' }}>My workspace</span>
                <DownOutlined style={{ fontSize: '12px', color: '#8c8c8c' }} />
              </div>
            </Dropdown>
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

        {/* Right: Navigation Tabs and User Profile */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '24px' }}>
          {/* Navigation Tabs */}
          <div style={{ display: 'flex', gap: '16px' }}>
            <button
              onClick={() => setActiveTab('apps')}
              style={{
                background: 'none',
                border: 'none',
                padding: '8px 16px',
                fontSize: '14px',
                fontWeight: activeTab === 'apps' ? '600' : '400',
                color: activeTab === 'apps' ? '#ff4d4f' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === 'apps' ? '2px solid #ff4d4f' : '2px solid transparent'
              }}
            >
              Apps
            </button>
            <button
              onClick={() => setActiveTab('models')}
              style={{
                background: 'none',
                border: 'none',
                padding: '8px 16px',
                fontSize: '14px',
                fontWeight: activeTab === 'models' ? '600' : '400',
                color: activeTab === 'models' ? '#ff4d4f' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === 'models' ? '2px solid #ff4d4f' : '2px solid transparent'
              }}
            >
              Models
            </button>
          </div>

          {/* User Profile */}
          <Avatar 
            icon={<UserOutlined />} 
            style={{ 
              backgroundColor: '#f0f0f0',
              color: '#8c8c8c'
            }}
          />
        </div>
      </div>

      {/* Filter & Action Section */}
      <div style={{ 
        display: 'flex', 
        alignItems: 'center', 
        justifyContent: 'space-between',
        marginBottom: '32px'
      }}>
        {/* Filter Input */}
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

        {/* Create Button */}
        <Button 
          type="primary" 
          icon={<PlusOutlined />}
          onClick={handleCreateApp}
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

      {/* Main Content: App Grid */}
      <Row gutter={[24, 24]}>
        {/* bpmn2 App Card */}
        <Col xs={24} sm={12} md={8} lg={6}>
          <Card
            hoverable
            onClick={() => handleAppClick('bpmn2')}
            style={{
              borderRadius: '12px',
              border: '1px solid #f0f0f0',
              height: '160px',
              position: 'relative',
              boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)'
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
            <Dropdown overlay={appMenu('bpmn2')} trigger={['click']}>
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
                }}
              >
                <MoreOutlined style={{ color: '#8c8c8c' }} />
              </div>
            </Dropdown>

            {/* App Icon */}
            <div style={{
              width: '48px',
              height: '48px',
              backgroundColor: '#1890ff',
              borderRadius: '50%',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              marginBottom: '16px'
            }}>
              <div style={{
                width: '24px',
                height: '24px',
                color: 'white',
                fontSize: '20px',
                fontWeight: 'bold',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center'
              }}>
                *
              </div>
            </div>

            {/* App Name */}
            <h3 style={{ 
              margin: '0',
              fontSize: '16px',
              fontWeight: '500',
              textAlign: 'center',
              color: '#262626'
            }}>
              bpmn2
            </h3>
          </Card>
        </Col>

        {/* bpmn1 App Card */}
        <Col xs={24} sm={12} md={8} lg={6}>
          <Card
            hoverable
            onClick={() => handleAppClick('bpmn1')}
            style={{
              borderRadius: '12px',
              border: '1px solid #f0f0f0',
              height: '160px',
              position: 'relative',
              boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)'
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
            <Dropdown overlay={appMenu('bpmn1')} trigger={['click']}>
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
                }}
              >
                <MoreOutlined style={{ color: '#8c8c8c' }} />
              </div>
            </Dropdown>

            {/* App Icon */}
            <div style={{
              width: '48px',
              height: '48px',
              backgroundColor: '#1890ff',
              borderRadius: '50%',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              marginBottom: '16px'
            }}>
              <div style={{
                width: '24px',
                height: '24px',
                color: 'white',
                fontSize: '20px',
                fontWeight: 'bold',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center'
              }}>
                *
              </div>
            </div>

            {/* App Name */}
            <h3 style={{ 
              margin: '0',
              fontSize: '16px',
              fontWeight: '500',
              textAlign: 'center',
              color: '#262626'
            }}>
              bpmn1
            </h3>
          </Card>
        </Col>

        {/* Add New App Card */}
        <Col xs={24} sm={12} md={8} lg={6}>
          <Card
            hoverable
            onClick={handleCreateApp}
            style={{
              borderRadius: '12px',
              border: '2px dashed #d9d9d9',
              height: '160px',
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
              Create new app
            </span>
          </Card>
        </Col>
      </Row>
    </div>
  );
}
