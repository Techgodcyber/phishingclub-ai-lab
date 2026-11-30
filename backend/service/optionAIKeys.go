package service

import (
	"context"
	"os"
	"strings"

	"github.com/go-errors/errors"
	"gorm.io/gorm"

	"github.com/phishingclub/phishingclub/data"
	"github.com/phishingclub/phishingclub/errs"
	"github.com/phishingclub/phishingclub/model"
)

const (
	AIProviderClaude   = "claude"
	AIProviderDeepseek = "deepseek"

	aiAPIKeyMaxLength = 512
	// aiAPIKeyHintMinLength is the shortest key that shows a hint, a shorter key
	// would show too much of itself
	aiAPIKeyHintMinLength = 16
	aiAPIKeyHintLength    = 4
)

// aiKeyConfig holds where a provider's key is saved and the environment variable
// that is used when no key is saved in the dashboard
type aiKeyConfig struct {
	optionKey string
	envVar    string
}

var aiKeyConfigs = map[string]aiKeyConfig{
	AIProviderClaude:   {optionKey: data.OptionKeyAIClaudeAPIKey, envVar: "CLAUDE_API_KEY"},
	AIProviderDeepseek: {optionKey: data.OptionKeyAIDeepseekAPIKey, envVar: "DEEPSEEK_API_KEY"},
}

// AIAPIKeyStatus says where the key for a provider comes from. The key itself is
// never returned, only a short hint from its end.
type AIAPIKeyStatus struct {
	Provider string `json:"provider"`
	// Source is "dashboard", "environment" or "none"
	Source string `json:"source"`
	Hint   string `json:"hint"`
}

func aiKeyConfigFor(provider string) (aiKeyConfig, error) {
	cfg, ok := aiKeyConfigs[provider]
	if !ok {
		return aiKeyConfig{}, errs.NewValidationError(errors.New("unknown AI provider"))
	}
	return cfg, nil
}

// aiKeyHint returns the last characters of a key, or nothing for a key too short to hide
func aiKeyHint(key string) string {
	if len(key) < aiAPIKeyHintMinLength {
		return ""
	}
	return key[len(key)-aiAPIKeyHintLength:]
}

// storedAIAPIKey returns the key saved in the dashboard, or an empty string when none is saved
func (o *Option) storedAIAPIKey(ctx context.Context, cfg aiKeyConfig) (string, error) {
	opt, err := o.OptionRepository.GetByKey(ctx, cfg.optionKey)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		o.Logger.Errorw("failed to get AI API key option", "error", err)
		return "", errs.Wrap(err)
	}
	return strings.TrimSpace(opt.Value.String()), nil
}

// ResolveAIAPIKey returns the key the AI assistant uses for a provider. A key saved in
// the dashboard takes priority over the environment variable. An empty string means no
// key is set. It has no authorization check because the AI assistant calls it.
func (o *Option) ResolveAIAPIKey(ctx context.Context, provider string) (string, error) {
	cfg, err := aiKeyConfigFor(provider)
	if err != nil {
		return "", err
	}
	stored, err := o.storedAIAPIKey(ctx, cfg)
	if err != nil {
		return "", err
	}
	if stored != "" {
		return stored, nil
	}
	return strings.TrimSpace(os.Getenv(cfg.envVar)), nil
}

// GetAIAPIKeyStatus reports where the key for a provider comes from (requires global auth)
func (o *Option) GetAIAPIKeyStatus(
	ctx context.Context,
	session *model.Session,
	provider string,
) (*AIAPIKeyStatus, error) {
	ae := NewAuditEvent("Option.GetAIAPIKeyStatus", session)
	isAuthorized, err := IsAuthorized(session, data.PERMISSION_ALLOW_GLOBAL)
	if err != nil && !errors.Is(err, errs.ErrAuthorizationFailed) {
		o.LogAuthError(err)
		return nil, errs.Wrap(err)
	}
	if !isAuthorized {
		o.AuditLogNotAuthorized(ae)
		return nil, errs.ErrAuthorizationFailed
	}
	cfg, err := aiKeyConfigFor(provider)
	if err != nil {
		return nil, err
	}
	stored, err := o.storedAIAPIKey(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if stored != "" {
		return &AIAPIKeyStatus{Provider: provider, Source: "dashboard", Hint: aiKeyHint(stored)}, nil
	}
	if env := strings.TrimSpace(os.Getenv(cfg.envVar)); env != "" {
		return &AIAPIKeyStatus{Provider: provider, Source: "environment", Hint: aiKeyHint(env)}, nil
	}
	return &AIAPIKeyStatus{Provider: provider, Source: "none"}, nil
}

// SetAIAPIKey saves the key for a provider in the dashboard (requires global auth).
// The key is kept out of the audit log.
func (o *Option) SetAIAPIKey(
	ctx context.Context,
	session *model.Session,
	provider string,
	key string,
) (err error) {
	ae := NewAuditEvent("Option.SetAIAPIKey", session)
	defer o.auditDone(ae, &err)
	ae.Details["provider"] = provider
	isAuthorized, err := IsAuthorized(session, data.PERMISSION_ALLOW_GLOBAL)
	if err != nil && !errors.Is(err, errs.ErrAuthorizationFailed) {
		o.LogAuthError(err)
		return errs.Wrap(err)
	}
	if !isAuthorized {
		o.AuditLogNotAuthorized(ae)
		return errs.ErrAuthorizationFailed
	}
	cfg, err := aiKeyConfigFor(provider)
	if err != nil {
		return err
	}
	key = strings.TrimSpace(key)
	if key == "" || len(key) > aiAPIKeyMaxLength || strings.ContainsAny(key, " \t\r\n") {
		return errs.NewValidationError(errors.New("invalid API key"))
	}
	return o.upsertOptionValue(ctx, cfg.optionKey, key)
}

// ClearAIAPIKey removes the key saved in the dashboard, so the environment variable
// is used again (requires global auth)
func (o *Option) ClearAIAPIKey(
	ctx context.Context,
	session *model.Session,
	provider string,
) (err error) {
	ae := NewAuditEvent("Option.ClearAIAPIKey", session)
	defer o.auditDone(ae, &err)
	ae.Details["provider"] = provider
	isAuthorized, err := IsAuthorized(session, data.PERMISSION_ALLOW_GLOBAL)
	if err != nil && !errors.Is(err, errs.ErrAuthorizationFailed) {
		o.LogAuthError(err)
		return errs.Wrap(err)
	}
	if !isAuthorized {
		o.AuditLogNotAuthorized(ae)
		return errs.ErrAuthorizationFailed
	}
	cfg, err := aiKeyConfigFor(provider)
	if err != nil {
		return err
	}
	return o.upsertOptionValue(ctx, cfg.optionKey, "")
}
