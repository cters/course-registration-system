/**
 * Store workflow design related parameters
 */
export default class BpmData {
  constructor() {
    this.controls = [] // Designer controls
    this.init()
  }

  init() {
    this.controls = [
      {
        action: 'create.start-event',
        title: 'Start'
      },
      {
        action: 'create.intermediate-event',
        title: 'Intermediate'
      },
      {
        action: 'create.end-event',
        title: 'End'
      },
      {
        action: 'create.exclusive-gateway',
        title: 'Gateway'
      },
      {
        action: 'create.task',
        title: 'Task'
      },
      {
        action: 'create.user-task',
        title: 'User Task'
      },
      {
        action: 'create.user-sign-task',
        title: 'Sign Task'
      },
      {
        action: 'create.subprocess-expanded',
        title: 'Subprocess'
      },
      {
        action: 'create.data-object',
        title: 'Data Object'
      },
      {
        action: 'create.data-store',
        title: 'Data Store'
      },
      {
        action: 'create.participant-expanded',
        title: 'Expanded Process'
      },
      {
        action: 'create.group',
        title: 'Group'
      }
    ]
  }

  // Get control configuration information
  getControl(action) {
    const result = this.controls.filter(item => item.action === action)
    return result[0] || {}
  }
}
