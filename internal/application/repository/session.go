package repository

import (
	"context"
	"errors"
	"time"

	"github.com/aegisones/aegisrag/internal/logger"
	"github.com/aegisones/aegisrag/internal/types"
	"github.com/aegisones/aegisrag/internal/types/interfaces"
	werrors "github.com/aegisones/aegisrag/internal/errors"
	"gorm.io/gorm"
)

// sessionRepository implements the SessionRepository interface
type sessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository creates a new session repository instance
func NewSessionRepository(db *gorm.DB) interfaces.SessionRepository {
	return &sessionRepository{db: db}
}

// Create creates a new session
func (r *sessionRepository) Create(ctx context.Context, session *types.Session) (*types.Session, error) {
	logger.Infof(ctx, "[Repository] Creating session: ID=%s, TenantID=%d, UserID=%s, Title=%s",
		session.ID, session.TenantID, session.UserID, session.Title)
	
	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Create(session).Error; err != nil {
		logger.Errorf(ctx, "[Repository] Failed to create session: ID=%s, TenantID=%d, UserID=%s, Error=%v",
			session.ID, session.TenantID, session.UserID, err)
		return nil, err
	}
	
	// Verify the session was created with user_id
	var createdSession types.Session
	if verifyErr := r.db.WithContext(ctx).First(&createdSession, "id = ?", session.ID).Error; verifyErr == nil {
		logger.Infof(ctx, "[Repository] Session created successfully: ID=%s, TenantID=%d, UserID=%s (verified from DB)",
			createdSession.ID, createdSession.TenantID, createdSession.UserID)
	} else {
		logger.Warnf(ctx, "[Repository] Session created but verification failed: ID=%s, Error=%v",
			session.ID, verifyErr)
	}
	
	// Return the session with generated ID
	return session, nil
}

// Get retrieves a session by ID (filtered by tenantID and userID)
// For backward compatibility: if session not found with current userID,
// try to find sessions with NULL user_id and update them with the current userID
func (r *sessionRepository) Get(ctx context.Context, tenantID uint64, userID string, id string) (*types.Session, error) {
	logger.Infof(ctx, "[Repository] Getting session: ID=%s, TenantID=%d, UserID=%s", id, tenantID, userID)
	
	var session types.Session
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&session, "id = ?", id).Error
	
	if err == nil {
		logger.Infof(ctx, "[Repository] Session found: ID=%s, TenantID=%d, UserID=%s (from DB: %s)",
			session.ID, session.TenantID, session.UserID, session.UserID)
		return &session, nil
	}
	
	logger.Warnf(ctx, "[Repository] Session not found with userID=%s, trying NULL user_id: ID=%s, TenantID=%d, Error=%v",
		userID, id, tenantID, err)
	
	// If not found, try to find session with NULL user_id (backward compatibility for old sessions)
	// This handles the case where old sessions were created before user_id was added
	var nullSession types.Session
	err2 := r.db.WithContext(ctx).
		Where("tenant_id = ? AND (user_id IS NULL OR user_id = '')", tenantID).
		First(&nullSession, "id = ?", id).Error
	
	if err2 == nil {
		logger.Infof(ctx, "[Repository] Found old session with NULL user_id: ID=%s, TenantID=%d, OldUserID=%s, Updating to UserID=%s",
			nullSession.ID, nullSession.TenantID, nullSession.UserID, userID)
		
		// Found session with NULL user_id, update it with current userID from context
		nullSession.UserID = userID
		updateErr := r.db.WithContext(ctx).Model(&nullSession).Update("user_id", userID).Error
		if updateErr == nil {
			logger.Infof(ctx, "[Repository] Successfully updated old session user_id: ID=%s, NewUserID=%s", nullSession.ID, userID)
			
			// Reload the session to get updated data
			var updatedSession types.Session
			reloadErr := r.db.WithContext(ctx).First(&updatedSession, "id = ?", id).Error
			if reloadErr == nil {
				logger.Infof(ctx, "[Repository] Session reloaded after update: ID=%s, TenantID=%d, UserID=%s (verified from DB)",
					updatedSession.ID, updatedSession.TenantID, updatedSession.UserID)
				return &updatedSession, nil
			}
			logger.Warnf(ctx, "[Repository] Failed to reload session after update: ID=%s, Error=%v", nullSession.ID, reloadErr)
			return &nullSession, nil
		}
		logger.Errorf(ctx, "[Repository] Failed to update old session user_id: ID=%s, Error=%v", nullSession.ID, updateErr)
	} else {
		logger.Warnf(ctx, "[Repository] Old session with NULL user_id also not found: ID=%s, TenantID=%d, Error=%v",
			id, tenantID, err2)
	}
	
	// Diagnostic query: check if session exists at all (without user_id/tenant_id filter)
	// This helps debug why the session wasn't found
	var diagnosticSession types.Session
	diagnosticErr := r.db.WithContext(ctx).First(&diagnosticSession, "id = ?", id).Error
	if diagnosticErr == nil {
		logger.Warnf(ctx, "[Repository] DIAGNOSTIC: Session exists but with different user_id/tenant_id. "+
			"Requested: tenant_id=%d, user_id=%s | Actual in DB: tenant_id=%d, user_id='%s'",
			tenantID, userID, diagnosticSession.TenantID, diagnosticSession.UserID)
	} else {
		logger.Warnf(ctx, "[Repository] DIAGNOSTIC: Session does not exist at all in database. ID=%s", id)
	}
	
	logger.Errorf(ctx, "[Repository] Session not found: ID=%s, TenantID=%d, UserID=%s", id, tenantID, userID)
	// Return ErrSessionNotFound instead of GORM error
	if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err2, gorm.ErrRecordNotFound) {
		return nil, werrors.ErrSessionNotFound
	}
	return nil, err
}

// GetByTenantID retrieves all sessions for a tenant (filtered by tenantID and userID)
// For backward compatibility: also includes sessions with NULL user_id
func (r *sessionRepository) GetByTenantID(ctx context.Context, tenantID uint64, userID string) ([]*types.Session, error) {
	var sessions []*types.Session
	
	// Query sessions that match the userID OR have NULL/empty user_id (for backward compatibility)
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND (user_id = ? OR user_id IS NULL OR user_id = '')", tenantID, userID).
		Order("created_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}
	
	// Update any sessions with NULL user_id to the current userID
	for _, session := range sessions {
		if session.UserID == "" {
			logger.Infof(ctx, "[Repository] Updating old session with NULL user_id: ID=%s, NewUserID=%s", session.ID, userID)
			if updateErr := r.db.WithContext(ctx).Model(session).Update("user_id", userID).Error; updateErr != nil {
				logger.Warnf(ctx, "[Repository] Failed to update session user_id: ID=%s, Error=%v", session.ID, updateErr)
			} else {
				session.UserID = userID
			}
		}
	}
	
	return sessions, nil
}

// GetPagedByTenantID retrieves sessions for a tenant with pagination (filtered by tenantID and userID)
// For backward compatibility: also includes sessions with NULL user_id
func (r *sessionRepository) GetPagedByTenantID(
	ctx context.Context, tenantID uint64, userID string, page *types.Pagination,
) ([]*types.Session, int64, error) {
	var sessions []*types.Session
	var total int64

	// Query condition: match userID OR have NULL/empty user_id (for backward compatibility)
	condition := "tenant_id = ? AND (user_id = ? OR user_id IS NULL OR user_id = '')"

	// First query the total count
	err := r.db.WithContext(ctx).
		Model(&types.Session{}).
		Where(condition, tenantID, userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Then query the paginated data
	err = r.db.WithContext(ctx).
		Where(condition, tenantID, userID).
		Order("created_at DESC").
		Offset(page.Offset()).
		Limit(page.Limit()).
		Find(&sessions).Error
	if err != nil {
		return nil, 0, err
	}

	// Update any sessions with NULL user_id to the current userID
	for _, session := range sessions {
		if session.UserID == "" {
			logger.Infof(ctx, "[Repository] Updating old session with NULL user_id: ID=%s, NewUserID=%s", session.ID, userID)
			if updateErr := r.db.WithContext(ctx).Model(session).Update("user_id", userID).Error; updateErr != nil {
				logger.Warnf(ctx, "[Repository] Failed to update session user_id: ID=%s, Error=%v", session.ID, updateErr)
			} else {
				session.UserID = userID
			}
		}
	}

	return sessions, total, nil
}

// Update updates a session (ensures tenantID and userID match)
func (r *sessionRepository) Update(ctx context.Context, session *types.Session) error {
	session.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", session.TenantID, session.UserID).
		Save(session).Error
}

// Delete deletes a session (filtered by tenantID and userID)
// For backward compatibility: also deletes sessions with NULL user_id
func (r *sessionRepository) Delete(ctx context.Context, tenantID uint64, userID string, id string) error {
	return r.db.WithContext(ctx).
		Where("tenant_id = ? AND (user_id = ? OR user_id IS NULL OR user_id = '')", tenantID, userID).
		Delete(&types.Session{}, "id = ?", id).Error
}
