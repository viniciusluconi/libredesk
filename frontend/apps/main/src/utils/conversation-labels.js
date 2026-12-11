import { getI18n } from '@main/i18n'

// Default statuses and priorities are stored by name in the database and the
// backend relies on those names, so they are only translated for display.
// Custom names created by admins are shown as they are.
const STATUS_KEYS = {
  Open: 'globals.terms.open',
  Snoozed: 'globals.terms.snoozed',
  Resolved: 'globals.terms.resolved',
  Closed: 'globals.terms.closed'
}

const PRIORITY_KEYS = {
  Low: 'globals.terms.low',
  Medium: 'globals.terms.medium',
  High: 'globals.terms.high'
}

function translate (keys, name) {
  if (!name) return name || ''
  const key = keys[name]
  const t = getI18n()?.global?.t
  return key && t ? t(key) : name
}

export const statusLabel = (name) => translate(STATUS_KEYS, name)

export const priorityLabel = (name) => translate(PRIORITY_KEYS, name)

// System email notification templates are looked up by name in the backend.
const NOTIFICATION_TEMPLATE_KEYS = {
  'Conversation assigned': 'admin.template.system.conversationAssigned',
  'New reply from contact': 'admin.template.system.newReply',
  'New reply on participating conversation': 'admin.template.system.newReplyParticipating',
  'Conversation reopened': 'admin.template.system.conversationReopened',
  'SLA breach warning': 'admin.template.system.slaBreachWarning',
  'SLA breached': 'admin.template.system.slaBreached',
  'Mentioned in conversation': 'admin.template.system.mentioned',
  'CSAT request': 'admin.template.system.csatRequest'
}

// The default roles are matched by name in the backend.
const ROLE_KEYS = {
  Admin: 'admin.role.default.admin',
  Agent: 'admin.role.default.agent'
}

export const notificationTemplateLabel = (name) => translate(NOTIFICATION_TEMPLATE_KEYS, name)

export const roleLabel = (name) => translate(ROLE_KEYS, name)
