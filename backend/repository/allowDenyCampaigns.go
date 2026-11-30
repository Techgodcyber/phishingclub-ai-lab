package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/phishingclub/phishingclub/database"
)

// CampaignIDsByAllowDenyID returns the ids of every campaign that uses an
// allow deny list
func (r *AllowDeny) CampaignIDsByAllowDenyID(ctx context.Context, id *uuid.UUID) ([]uuid.UUID, error) {
	raw := []string{}
	err := r.DB.WithContext(ctx).
		Table(database.CAMPAIGN_ALLOW_DENY_TABLE).
		Where("allow_deny_id = ?", id.String()).
		Pluck("campaign_id", &raw).Error
	if err != nil {
		return nil, err
	}
	ids := []uuid.UUID{}
	for _, value := range raw {
		campaignID, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, campaignID)
	}
	return ids, nil
}
