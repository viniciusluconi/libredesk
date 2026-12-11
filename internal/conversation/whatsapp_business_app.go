package conversation

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
)

// Messages copied from the WhatsApp Business app of a coexistence number:
// echoes of what the business sent from the app, and the chat history sync.

// LatestConversationForContact returns the contact's most recent conversation in the inbox, in any status.
func (m *Manager) LatestConversationForContact(contactID, inboxID int) (int, string, error) {
	var row struct {
		ID   int    `db:"id"`
		UUID string `db:"uuid"`
	}
	err := m.db.Get(&row, `SELECT id, uuid FROM conversations WHERE contact_id = $1 AND inbox_id = $2 ORDER BY created_at DESC LIMIT 1`, contactID, inboxID)
	if err != nil {
		return 0, "", err
	}
	return row.ID, row.UUID, nil
}

// WhatsAppHistoryConversation returns the conversation that receives a contact's
// imported history: their latest conversation in the inbox, or a new one that is
// marked resolved so old chats stay out of the agents' queue. A new one is not
// broadcast, so agents never see it open.
func (m *Manager) WhatsAppHistoryConversation(contactID, inboxID int) (int, string, error) {
	id, uuid, err := m.LatestConversationForContact(contactID, inboxID)
	if err == nil {
		return id, uuid, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, "", fmt.Errorf("looking up conversation: %w", err)
	}
	id, uuid, err = m.createConversation(contactID, inboxID, "", time.Now(), "", false,
		map[string]any{"whatsapp_history_import": true}, nil, 0, 0, false)
	if err != nil {
		return 0, "", fmt.Errorf("creating conversation: %w", err)
	}
	if _, err := m.db.Exec(`UPDATE conversations
		SET status_id = (SELECT id FROM conversation_statuses WHERE name = $2), resolved_at = NOW(),
			last_message_at = NULL, last_interaction_at = NULL
		WHERE id = $1`, id, models.StatusResolved); err != nil {
		m.lo.Error("error resolving imported whatsapp history conversation", "conversation_id", id, "error", err)
	}
	return id, uuid, nil
}

// InsertWhatsAppCopy stores a live copy of a message sent from the WhatsApp
// Business app. It is broadcast like any message but runs no incoming hooks.
func (m *Manager) InsertWhatsAppCopy(msg *models.Message) error {
	if err := m.uploadMessageAttachments(msg); err != nil {
		return fmt.Errorf("uploading whatsapp attachments: %w", err)
	}
	return m.InsertMessage(msg)
}

// ImportWhatsAppMessage stores a history message with its original time. It runs
// no hooks, webhooks or broadcasts, and only moves the conversation's last message
// and, for customer messages, its last inbound time forward, so chunks arriving
// out of order keep the newest one.
func (m *Manager) ImportWhatsAppMessage(msg *models.Message, at time.Time) error {
	if at.IsZero() {
		at = time.Now()
	}
	if err := m.uploadMessageAttachments(msg); err != nil {
		return fmt.Errorf("uploading whatsapp attachments: %w", err)
	}

	tx, err := m.db.Beginx()
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := m.InsertMessageTx(tx, msg); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE conversation_messages SET created_at = $2, updated_at = $2 WHERE id = $1`, msg.ID, at); err != nil {
		return fmt.Errorf("setting imported message time: %w", err)
	}

	preview := strings.TrimSpace(msg.TextContent)
	if preview == "" && len(msg.Media) > 0 {
		preview = m.getMediaPreview(msg.Media[0])
	}
	if _, err := tx.Exec(`UPDATE conversations SET
			last_message = $2, last_message_sender = $3, last_message_sender_id = $4, last_message_at = $5,
			last_interaction = $2, last_interaction_sender = $3, last_interaction_sender_id = $4, last_interaction_at = $5
		WHERE id = $1 AND (last_message_at IS NULL OR last_message_at < $5)`,
		msg.ConversationID, preview, msg.SenderType, msg.SenderID, at); err != nil {
		return fmt.Errorf("updating conversation last message: %w", err)
	}
	// A customer's message opens the 24h reply window from its original time.
	if msg.Type == models.MessageIncoming {
		if _, err := tx.Exec(`UPDATE conversations SET last_inbound_at = GREATEST(last_inbound_at, $2) WHERE id = $1`,
			msg.ConversationID, at); err != nil {
			return fmt.Errorf("updating conversation last inbound time: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing imported message: %w", err)
	}
	m.addConversationParticipant(msg.SenderID, msg.ConversationUUID)
	return nil
}
