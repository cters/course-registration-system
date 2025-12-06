'use client';

import React, { useState } from 'react';
import { Button, Input, Tooltip, Divider } from 'antd';
import {
  LeftOutlined,
  PlayCircleOutlined,
  SaveOutlined,
  UndoOutlined,
  RedoOutlined,
  SettingOutlined,
  DownloadOutlined,
  UploadOutlined,
  FolderOutlined,
  EditOutlined,
  HistoryOutlined,
  PropertySafetyOutlined,
} from '@ant-design/icons';

interface FormToolbarProps {
  formName?: string;
  formKey?: string;
  documentation?: string;
  creationDate?: string;
  modificationDate?: string;
  onPlay?: () => void;
  onSave?: () => void;
  onLoad?: () => void;
  onModelTree?: () => void;
  onSettings?: () => void;
  onDownload?: () => void;
  onUpload?: () => void;
  onUndo?: () => void;
  onRedo?: () => void;
  onBack?: () => void;
  onFormNameChange?: (name: string) => void;
  onDocumentationChange?: (doc: string) => void;
}

export default function FormToolbar({
  formName = 'Untitled Form',
  formKey = 'form-1',
  documentation = '',
  creationDate = '',
  modificationDate = '',
  onPlay,
  onSave,
  onLoad,
  onModelTree,
  onSettings,
  onDownload,
  onUpload,
  onUndo,
  onRedo,
  onBack,
  onFormNameChange,
  onDocumentationChange,
}: FormToolbarProps) {
  const [isEditingName, setIsEditingName] = useState(false);
  const [isEditingDoc, setIsEditingDoc] = useState(false);
  const [tempName, setTempName] = useState(formName);
  const [tempDoc, setTempDoc] = useState(documentation);

  const handleNameEdit = () => {
    setTempName(formName);
    setIsEditingName(true);
  };

  const handleNameSave = () => {
    onFormNameChange?.(tempName);
    setIsEditingName(false);
  };

  const handleNameCancel = () => {
    setTempName(formName);
    setIsEditingName(false);
  };

  const handleDocEdit = () => {
    setTempDoc(documentation);
    setIsEditingDoc(true);
  };

  const handleDocSave = () => {
    onDocumentationChange?.(tempDoc);
    setIsEditingDoc(false);
  };

  const handleDocCancel = () => {
    setTempDoc(documentation);
    setIsEditingDoc(false);
  };

  return (
    <div className="bg-white border-b border-gray-200">
      {/* Top Header Row */}
      <div className="h-14 flex items-center justify-between px-4">
        {/* Left: Navigation and Title */}
        <div className="flex items-center gap-4">
          <Tooltip title="Back">
            <Button 
              type="text" 
              icon={<LeftOutlined />} 
              onClick={onBack}
              className="flex items-center justify-center"
            />
          </Tooltip>
          
          <div className="flex items-center gap-2">
            <PropertySafetyOutlined className="text-blue-600 text-lg" />
            <span className="text-lg font-semibold text-gray-900">Form Builder</span>
          </div>
        </div>

        {/* Right: Action Buttons */}
        <div className="flex items-center gap-1">
          <Tooltip title="Preview Form">
            <Button type="text" icon={<PlayCircleOutlined />} onClick={onPlay} />
          </Tooltip>
          
          <Tooltip title="Save Form">
            <Button type="text" icon={<SaveOutlined />} onClick={onSave} />
          </Tooltip>

          <Tooltip title="Load Form">
            <Button type="text" icon={<UploadOutlined />} onClick={onLoad} />
          </Tooltip>
          
          <Divider type="vertical" className="mx-2" />
          
          <Tooltip title="Undo">
            <Button type="text" icon={<UndoOutlined />} onClick={onUndo} disabled />
          </Tooltip>
          
          <Tooltip title="Redo">
            <Button type="text" icon={<RedoOutlined />} onClick={onRedo} disabled />
          </Tooltip>
          
          <Divider type="vertical" className="mx-2" />
          
          <Tooltip title="Model Tree">
            <Button type="text" icon={<FolderOutlined />} onClick={onModelTree} />
          </Tooltip>
          
          <Tooltip title="History">
            <Button type="text" icon={<HistoryOutlined />} />
          </Tooltip>
          
          <Tooltip title="Download">
            <Button type="text" icon={<DownloadOutlined />} onClick={onDownload} />
          </Tooltip>
          
          <Tooltip title="Upload">
            <Button type="text" icon={<UploadOutlined />} onClick={onUpload} />
          </Tooltip>
          
          <Tooltip title="Settings">
            <Button type="text" icon={<SettingOutlined />} onClick={onSettings} />
          </Tooltip>
        </div>
      </div>

      {/* Bottom Info Row */}
      <div className="h-12 bg-gray-50 border-t border-gray-100 flex items-center justify-between px-4">
        {/* Left: Form Information */}
        <div className="flex items-center gap-6">
          {/* Form Name */}
          <div className="flex items-center gap-2">
            <span className="text-sm text-gray-500">Form:</span>
            {isEditingName ? (
              <Input
                value={tempName}
                onChange={(e) => setTempName(e.target.value)}
                onPressEnter={handleNameSave}
                onBlur={handleNameSave}
                onKeyDown={(e) => e.key === 'Escape' && handleNameCancel()}
                autoFocus
                className="w-40"
                size="small"
              />
            ) : (
              <div className="flex items-center gap-1">
                <span className="text-sm font-medium text-gray-900">{formName}</span>
                <Button
                  type="text"
                  size="small"
                  icon={<EditOutlined />}
                  onClick={handleNameEdit}
                  className="text-gray-400 hover:text-gray-600"
                />
              </div>
            )}
          </div>

          {/* Form Key */}
          <div className="flex items-center gap-2">
            <span className="text-sm text-gray-500">Key:</span>
            <span className="text-sm text-gray-700 font-mono">{formKey}</span>
          </div>

          {/* Documentation */}
          <div className="flex items-center gap-2">
            <span className="text-sm text-gray-500">Documentation:</span>
            {isEditingDoc ? (
              <Input
                value={tempDoc}
                onChange={(e) => setTempDoc(e.target.value)}
                onPressEnter={handleDocSave}
                onBlur={handleDocSave}
                onKeyDown={(e) => e.key === 'Escape' && handleDocCancel()}
                placeholder="Add documentation..."
                autoFocus
                className="w-60"
                size="small"
              />
            ) : (
              <div className="flex items-center gap-1">
                <span className="text-sm text-gray-700 max-w-xs truncate">
                  {documentation || 'No documentation'}
                </span>
                <Button
                  type="text"
                  size="small"
                  icon={<EditOutlined />}
                  onClick={handleDocEdit}
                  className="text-gray-400 hover:text-gray-600"
                />
              </div>
            )}
          </div>
        </div>

        {/* Right: Timestamps */}
        <div className="flex items-center gap-6 text-xs text-gray-500">
          {creationDate && (
            <div>
              <span>Created: </span>
              <span>{creationDate}</span>
            </div>
          )}
          {modificationDate && (
            <div>
              <span>Modified: </span>
              <span>{modificationDate}</span>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

