'use client';

import React, { useState } from 'react';
import { Button, Tooltip } from 'antd';
import { 
  PlayCircleOutlined,
  UserOutlined,
  AppstoreOutlined,
  SettingOutlined,
  ApiOutlined,
  GatewayOutlined,
  StopOutlined,
  ClockCircleOutlined,
  MessageOutlined,
  ExclamationCircleOutlined,
  ExpandOutlined,
  CompressOutlined,
  TeamOutlined,
  PartitionOutlined
} from '@ant-design/icons';

interface PaletteItem {
  id: string;
  name: string;
  icon: React.ReactNode;
  type: string;
  category: 'quick' | 'favorites' | 'events' | 'activities' | 'gateways' | 'swimlanes';
  options?: any;
}

interface CustomPaletteProps {
  onElementClick: (elementType: string, options?: any) => void;
  onElementDragStart: (elementType: string, options?: any) => void;
  isVisible: boolean;
  onToggle: () => void;
}

const paletteItems: PaletteItem[] = [
  // Quick draw items
  {
    id: 'start-event',
    name: 'Start event',
    icon: <PlayCircleOutlined />,
    type: 'bpmn:StartEvent',
    category: 'quick'
  },
  // Activities items
  {
    id: 'activities-user-task',
    name: 'User task',
    icon: <UserOutlined />,
    type: 'bpmn:UserTask',
    category: 'activities'
  },
  {
    id: 'activities-case-task',
    name: 'Case task',
    icon: <UserOutlined />,
    // Keeping consistent with existing quick item mapping
    type: 'bpmn:UserTask',
    category: 'activities'
  },
  {
    id: 'activities-service-task',
    name: 'Service task',
    icon: <SettingOutlined />,
    type: 'bpmn:ServiceTask',
    category: 'activities'
  },
  {
    id: 'activities-business-rule-task',
    name: 'Business rule task',
    icon: <ApiOutlined />,
    type: 'bpmn:BusinessRuleTask',
    category: 'activities'
  },
  {
    id: 'activities-http-task',
    name: 'HTTP task',
    icon: <SettingOutlined />,
    type: 'bpmn:ServiceTask',
    category: 'activities',
    options: { 
      isHttpTask: true
    }
  },
  {
    id: 'activities-decision-task',
    name: 'Decision task',
    icon: <ApiOutlined />,
    type: 'bpmn:BusinessRuleTask',
    category: 'activities',
    options: { 
      isDecisionTask: true
    }
  },
  // Events items
  {
    id: 'timer-intermediate-event',
    name: 'Timer intermediate event',
    icon: <ClockCircleOutlined />,
    type: 'bpmn:IntermediateCatchEvent',
    category: 'events',
    options: { eventDefinitionType: 'bpmn:TimerEventDefinition' }
  },
  {
    id: 'user-task',
    name: 'User task',
    icon: <UserOutlined />,
    type: 'bpmn:UserTask',
    category: 'quick'
  },
  {
    id: 'subprocess',
    name: 'Subprocess',
    icon: <AppstoreOutlined />,
    type: 'bpmn:SubProcess',
    category: 'quick'
  },
  {
    id: 'call-activity',
    name: 'Call activity',
    icon: <ApiOutlined />,
    type: 'bpmn:CallActivity',
    category: 'quick'
  },
  {
    id: 'case-task',
    name: 'Case task',
    icon: <UserOutlined />,
    type: 'bpmn:UserTask',
    category: 'quick'
  },
  {
    id: 'exclusive-gateway',
    name: 'Exclusive gateway',
    icon: <GatewayOutlined />,
    type: 'bpmn:ExclusiveGateway',
    category: 'quick'
  },
  {
    id: 'timer-boundary-event',
    name: 'Timer boundary event',
    icon: <ClockCircleOutlined />,
    type: 'bpmn:BoundaryEvent',
    category: 'quick'
  },
  {
    id: 'pool',
    name: 'Pool',
    icon: <TeamOutlined />,
    type: 'bpmn:Participant',
    category: 'quick'
  },
  {
    id: 'lane',
    name: 'Lane',
    icon: <PartitionOutlined />,
    type: 'bpmn:Lane',
    category: 'quick'
  },
  {
    id: 'end-event',
    name: 'End event',
    icon: <StopOutlined />,
    type: 'bpmn:EndEvent',
    category: 'quick'
  },
  {
    id: 'service-task',
    name: 'Service task',
    icon: <SettingOutlined />,
    type: 'bpmn:ServiceTask',
    category: 'quick'
  },
  
  // Favorites items
  {
    id: 'user-task-fav',
    name: 'User task',
    icon: <UserOutlined />,
    type: 'bpmn:UserTask',
    category: 'favorites'
  },
  {
    id: 'service-task-fav',
    name: 'Service task',
    icon: <SettingOutlined />,
    type: 'bpmn:ServiceTask',
    category: 'favorites'
  },
  {
    id: 'call-activity-fav',
    name: 'Call activity',
    icon: <ApiOutlined />,
    type: 'bpmn:CallActivity',
    category: 'favorites'
  },
  {
    id: 'exclusive-gateway-fav',
    name: 'Exclusive gateway',
    icon: <GatewayOutlined />,
    type: 'bpmn:ExclusiveGateway',
    category: 'favorites'
  }
];

const CustomPalette: React.FC<CustomPaletteProps> = ({ onElementClick, onElementDragStart, isVisible, onToggle }) => {
  const [showDetails, setShowDetails] = useState(false);

  const handleElementClick = (e: React.MouseEvent, item: PaletteItem) => {
    e.preventDefault();
    e.stopPropagation();
    
    // Add visual feedback for click
    const target = e.currentTarget as HTMLElement;
    target.style.opacity = '0.7';
    target.style.transform = 'scale(0.98)';
    target.style.transition = 'all 0.15s ease';
    
    // Ensure icon color is preserved during click
    const icon = target.querySelector('.anticon') as HTMLElement;
    if (icon) {
      icon.style.color = '#1890ff';
    }
    
    // Call the parent's click handler to restore functionality
    onElementClick(item.type, item.options);
    
    // Restore visual state after a short delay
    setTimeout(() => {
      target.style.opacity = '1';
      target.style.transform = 'scale(1)';
      // Ensure icon color remains blue
      if (icon) {
        icon.style.color = '#1890ff';
      }
    }, 150);
  };

  const handleDragStart = (e: React.DragEvent, item: PaletteItem) => {
    console.log('🚀 Drag started from custom palette:', item.type, item.options);
    
    // Set the BPMN element data for the canvas to receive
    e.dataTransfer.setData('application/bpmn-element', JSON.stringify({
      type: item.type,
      name: item.name,
      options: item.options
    }));
    
    // Also set as text for debugging
    e.dataTransfer.setData('text/plain', `${item.type}:${item.name}`);
    
    // Set drag effect
    e.dataTransfer.effectAllowed = 'copy';
    
    // Create custom drag image for better visual feedback
    const dragImage = createDragImage(item);
    e.dataTransfer.setDragImage(dragImage, 50, 25);
    
    // Call the parent's drag start handler
    onElementDragStart(item.type);
    
    // Add visual feedback for drag start
    const target = e.currentTarget as HTMLElement;
    target.style.opacity = '0.5';
    target.style.transform = 'scale(0.95)';
    target.style.transition = 'all 0.2s ease';
    
    // Ensure icon color is preserved during drag
    const icon = target.querySelector('.anticon') as HTMLElement;
    if (icon) {
      icon.style.color = '#1890ff';
    }
  };

  const createDragImage = (item: PaletteItem) => {
    const dragImage = document.createElement('div');
    dragImage.style.cssText = `
      position: absolute;
      top: -1000px;
      left: -1000px;
      width: 100px;
      height: 50px;
      background: rgba(24, 144, 255, 0.1);
      border: 2px dashed #1890ff;
      border-radius: 4px;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 12px;
      color: #1890ff;
      font-weight: 500;
      pointer-events: none;
      z-index: 9999;
    `;
    
    dragImage.textContent = item.name;
    document.body.appendChild(dragImage);
    
    // Clean up after a short delay
    setTimeout(() => {
      if (document.body.contains(dragImage)) {
        document.body.removeChild(dragImage);
      }
    }, 1000);
    
    return dragImage;
  };

  const handleDragEnd = (e: React.DragEvent) => {
    // Restore visual state
    const target = e.currentTarget as HTMLElement;
    target.style.opacity = '1';
    target.style.transform = 'scale(1)';
    target.style.transition = 'all 0.2s ease';
    
    // Ensure icon color is restored
    const icon = target.querySelector('.anticon') as HTMLElement;
    if (icon) {
      icon.style.color = '#1890ff';
    }
  };

  const handleMouseDown = (e: React.MouseEvent) => {
    // Prevent default to avoid text selection
    e.preventDefault();
  };

  const toggleDetails = () => {
    setShowDetails(!showDetails);
  };

  if (!isVisible) {
    return (
      <div style={{
        position: 'absolute',
        left: '10px',
        top: '50%',
        transform: 'translateY(-50%)',
        zIndex: 1000
      }}>
        <Button
          type="primary"
          icon={<ExpandOutlined />}
          onClick={onToggle}
          style={{
            borderRadius: '4px',
            boxShadow: '0 2px 8px rgba(0,0,0,0.15)'
          }}
        />
      </div>
    );
  }

  return (
    <div className={`z-[9999] rounded shadow-lg bg-white box-content flex flex-col p-1 h-auto ${showDetails ? 'w-[250px]' : 'w-[50px]'} h-full max-h-[calc(100%-224px)]`} style={{
      position: 'absolute',
      left: '10px',
      top: '50%',
      transform: 'translateY(-50%)',
      transition: 'width 0.3s ease'
    }}>
      {/* Header */}
      <div style={{
        padding: '12px',
        borderBottom: '1px solid #f0f0f0',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        {showDetails && (
          <div style={{
            display: 'flex',
            alignItems: 'center',
            gap: '8px',
            flex: 1
          }}>
            <input
              type="text"
              placeholder="Search"
              style={{
                border: '1px solid #d9d9d9',
                borderRadius: '4px',
                padding: '4px 8px',
                fontSize: '12px',
                width: '100%',
                outline: 'none',
                color: '#000000',
                backgroundColor: '#ffffff'
              }}
            />
          </div>
        )}
        <Button
          type="text"
          size="small"
          icon={showDetails ? <CompressOutlined /> : <ExpandOutlined />}
          onClick={toggleDetails}
          style={{ marginLeft: showDetails ? '8px' : '0' }}
        />
      </div>

      {/* Content */}
      <div className="overflow-y-auto flex-1" style={{ padding: '8px' }}>
        {showDetails ? (
          <div>
            {/* Quick draw section */}
            <div style={{ marginBottom: '16px' }}>
              <div style={{
                fontSize: '12px',
                color: '#8c8c8c',
                textAlign: 'center',
                marginBottom: '8px',
                borderBottom: '1px solid #f0f0f0',
                paddingBottom: '4px'
              }}>
                Quick draw
              </div>
              {paletteItems
                .filter(item => item.category === 'quick')
                .map(item => (
                  <Tooltip key={item.id} title={item.name} placement="right">
                    <div
                      draggable
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: '8px',
                        padding: '6px 8px',
                        borderRadius: '4px',
                        cursor: 'grab',
                        fontSize: '12px',
                        color: '#262626'
                      }}
                      onClick={(e) => handleElementClick(e, item)}
                      onDragStart={(e) => handleDragStart(e, item)}
                      onDragEnd={handleDragEnd}
                      onMouseDown={handleMouseDown}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.backgroundColor = '#f5f5f5';
                        // Ensure icon color is preserved
                        const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                        if (icon) {
                          icon.style.color = '#1890ff';
                        }
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.backgroundColor = 'transparent';
                        // Reset icon color
                        const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                        if (icon) {
                          icon.style.color = '#1890ff';
                        }
                      }}
                    >
                      <div style={{
                        width: '16px',
                        height: '16px',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        color: '#1890ff'
                      }}>
                        {item.icon}
                      </div>
                      <span>{item.name}</span>
                    </div>
                  </Tooltip>
                ))}
            </div>

            {/* Favorites section */}
            <div>
              {/* Activities section */}
              <div style={{ marginBottom: '16px' }}>
                <div style={{
                  fontSize: '12px',
                  color: '#8c8c8c',
                  textAlign: 'center',
                  marginBottom: '8px',
                  borderBottom: '1px solid #f0f0f0',
                  paddingBottom: '4px'
                }}>
                  Activities
                </div>
                {paletteItems
                  .filter(item => item.category === 'activities')
                  .map(item => (
                    <Tooltip key={item.id} title={item.name} placement="right">
                      <div
                        draggable
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          gap: '8px',
                          padding: '6px 8px',
                          borderRadius: '4px',
                          cursor: 'grab',
                          fontSize: '12px',
                          color: '#262626'
                        }}
                        onClick={(e) => handleElementClick(e, item)}
                        onDragStart={(e) => handleDragStart(e, item)}
                        onDragEnd={handleDragEnd}
                        onMouseDown={handleMouseDown}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = '#f5f5f5';
                          const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                          if (icon) icon.style.color = '#1890ff';
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = 'transparent';
                          const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                          if (icon) icon.style.color = '#1890ff';
                        }}
                      >
                        <div style={{
                          width: '16px',
                          height: '16px',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          color: '#1890ff'
                        }}>
                          {item.icon}
                        </div>
                        <span>{item.name}</span>
                      </div>
                    </Tooltip>
                  ))}
              </div>

              {/* Catching intermediate events section */}
              <div style={{ marginBottom: '16px' }}>
                <div style={{
                  fontSize: '12px',
                  color: '#8c8c8c',
                  textAlign: 'center',
                  marginBottom: '8px',
                  borderBottom: '1px solid #f0f0f0',
                  paddingBottom: '4px'
                }}>
                  Catching intermediate events
                </div>
                {paletteItems
                  .filter(item => item.category === 'events')
                  .map(item => (
                    <Tooltip key={item.id} title={item.name} placement="right">
                      <div
                        draggable
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          gap: '8px',
                          padding: '6px 8px',
                          borderRadius: '4px',
                          cursor: 'grab',
                          fontSize: '12px',
                          color: '#262626'
                        }}
                        onClick={(e) => handleElementClick(e, item)}
                        onDragStart={(e) => handleDragStart(e, item)}
                        onDragEnd={handleDragEnd}
                        onMouseDown={handleMouseDown}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = '#f5f5f5';
                          const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                          if (icon) icon.style.color = '#1890ff';
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = 'transparent';
                          const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                          if (icon) icon.style.color = '#1890ff';
                        }}
                      >
                        <div style={{
                          width: '16px',
                          height: '16px',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          color: '#1890ff'
                        }}>
                          {item.icon}
                        </div>
                        <span>{item.name}</span>
                      </div>
                    </Tooltip>
                  ))}
              </div>

              <div style={{
                fontSize: '12px',
                color: '#8c8c8c',
                textAlign: 'center',
                marginBottom: '8px',
                borderBottom: '1px solid #f0f0f0',
                paddingBottom: '4px'
              }}>
                Favorites
              </div>
              {paletteItems
                .filter(item => item.category === 'favorites')
                .map(item => (
                  <Tooltip key={item.id} title={item.name} placement="right">
                    <div
                      draggable
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: '8px',
                        padding: '6px 8px',
                        borderRadius: '4px',
                        cursor: 'grab',
                        fontSize: '12px',
                        color: '#262626'
                      }}
                      onClick={(e) => handleElementClick(e, item)}
                      onDragStart={(e) => handleDragStart(e, item)}
                      onDragEnd={handleDragEnd}
                      onMouseDown={handleMouseDown}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.backgroundColor = '#f5f5f5';
                        // Ensure icon color is preserved
                        const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                        if (icon) {
                          icon.style.color = '#1890ff';
                        }
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.backgroundColor = 'transparent';
                        // Reset icon color
                        const icon = e.currentTarget.querySelector('.anticon') as HTMLElement;
                        if (icon) {
                          icon.style.color = '#1890ff';
                        }
                      }}
                    >
                      <div style={{
                        width: '16px',
                        height: '16px',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        color: '#1890ff'
                      }}>
                        {item.icon}
                      </div>
                      <span>{item.name}</span>
                    </div>
                  </Tooltip>
                ))}
            </div>

            {/* Bottom navigation */}
            <div style={{
              marginTop: '16px',
              paddingTop: '8px',
              borderTop: '1px solid #f0f0f0',
              display: 'flex',
              justifyContent: 'center',
              gap: '8px'
            }}>
              <Button
                type="text"
                size="small"
                icon={<AppstoreOutlined />}
                style={{ color: '#8c8c8c' }}
              />
              <Button
                type="text"
                size="small"
                icon={<ExpandOutlined />}
                style={{ color: '#8c8c8c' }}
              />
            </div>
          </div>
        ) : (
          // Compact view - just icons
          <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
            {paletteItems.slice(0, 11).map(item => (
              <Tooltip key={item.id} title={item.name} placement="right">
                <div
                  draggable
                  onClick={(e) => handleElementClick(e, item)}
                  onDragStart={(e) => handleDragStart(e, item)}
                  onDragEnd={handleDragEnd}
                  onMouseDown={handleMouseDown}
                  style={{
                    width: '32px',
                    height: '32px',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    color: '#1890ff',
                    cursor: 'grab',
                    borderRadius: '4px',
                    transition: 'background-color 0.2s ease'
                  }}
                  onMouseEnter={(e) => {
                    e.currentTarget.style.backgroundColor = '#f5f5f5';
                  }}
                  onMouseLeave={(e) => {
                    e.currentTarget.style.backgroundColor = 'transparent';
                  }}
                >
                  {item.icon}
                </div>
              </Tooltip>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default CustomPalette;
