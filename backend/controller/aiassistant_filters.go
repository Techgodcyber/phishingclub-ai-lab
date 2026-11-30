package controller

import (
	"context"
	"fmt"
	"strings"

	"github.com/phishingclub/phishingclub/model"
)

// setCampaignObfuscation turns obfuscation on or off for a lab campaign
func (a *AIAssistant) setCampaignObfuscation(ctx context.Context, session *model.Session, params map[string]interface{}) AIActionResponse {
	campaignID, err := aiUUID(params, "campaign_id")
	if err != nil {
		return aiFail(err)
	}
	value, ok := params["obfuscate"].(bool)
	if !ok {
		return aiFailMsg("obfuscate must be true or false")
	}
	campaign, err := a.requireLabCampaign(ctx, session, campaignID)
	if err != nil {
		return aiFail(err)
	}
	if err := a.updateLabCampaign(ctx, session, campaign, campaignID, map[string]interface{}{"obfuscate": value}); err != nil {
		return aiFail(err)
	}
	return aiOK(map[string]interface{}{
		"campaign_id": campaignID.String(),
		"obfuscate":   value,
		"message":     "Obfuscation setting saved",
	})
}

// createAllowDeny creates an allow or deny filter list. The list does nothing
// until it is attached to a lab campaign with set_campaign_bot_filter.
func (a *AIAssistant) createAllowDeny(ctx context.Context, session *model.Session, params map[string]interface{}) AIActionResponse {
	name := aiString(params, "name")
	if name == "" {
		return aiFailMsg("name parameter is required")
	}
	allowed, err := aiFilterType(params)
	if err != nil {
		return aiFail(err)
	}
	fields := aiFilterFields(params)
	if len(fields) == 0 {
		return aiFailMsg("set at least one of cidrs, ja4, countries, asns, or headers")
	}
	body := map[string]interface{}{
		"name":    name,
		"allowed": allowed,
	}
	for key, value := range fields {
		body[key] = value
	}
	var list model.AllowDeny
	if err := aiDecode(body, &list); err != nil {
		return aiFail(err)
	}
	id, err := a.AllowDenyService.Create(ctx, session, &list)
	if err != nil {
		return aiFail(err)
	}
	return aiOK(map[string]interface{}{
		"allow_deny_id": aiIDString(id),
		"name":          name,
		"type":          aiFilterTypeName(allowed),
		"message":       fmt.Sprintf("Filter list '%s' created. Attach it to a lab campaign with set_campaign_bot_filter.", name),
	})
}

// editAllowDeny changes a filter list. A list used by any campaign outside the
// lab is refused, and its type can not change while a campaign uses it.
func (a *AIAssistant) editAllowDeny(ctx context.Context, session *model.Session, params map[string]interface{}) AIActionResponse {
	listID, err := aiUUID(params, "allow_deny_id")
	if err != nil {
		return aiFail(err)
	}
	campaignIDs, err := a.AllowDenyRepo.CampaignIDsByAllowDenyID(ctx, listID)
	if err != nil {
		return aiFail(err)
	}
	for i := range campaignIDs {
		if _, err := a.requireLabCampaign(ctx, session, &campaignIDs[i]); err != nil {
			return aiFailMsg("this filter list is used by a campaign outside the lab, so it can not be changed: " + err.Error())
		}
	}
	body := map[string]interface{}{}
	if name := aiString(params, "name"); name != "" {
		body["name"] = name
	}
	if aiString(params, "type") != "" {
		allowed, err := aiFilterType(params)
		if err != nil {
			return aiFail(err)
		}
		if len(campaignIDs) > 0 {
			return aiFailMsg("the type of a filter list can not change while a campaign uses it")
		}
		body["allowed"] = allowed
	}
	for key, value := range aiFilterFields(params) {
		body[key] = value
	}
	if len(body) == 0 {
		return aiFailMsg("set name, type, cidrs, ja4, countries, asns, or headers to change")
	}
	var update model.AllowDeny
	if err := aiDecode(body, &update); err != nil {
		return aiFail(err)
	}
	if err := a.AllowDenyService.Update(ctx, session, listID, &update); err != nil {
		return aiFail(err)
	}
	return aiOK(map[string]interface{}{
		"allow_deny_id":        listID.String(),
		"changed":              body,
		"campaigns_using_list": len(campaignIDs),
		"message":              "Filter list saved",
	})
}

// aiFilterType reads the required type param: allow or deny
func aiFilterType(params map[string]interface{}) (bool, error) {
	switch strings.ToLower(aiString(params, "type")) {
	case "allow":
		return true, nil
	case "deny":
		return false, nil
	}
	return false, fmt.Errorf("type must be allow or deny")
}

// aiFilterTypeName returns the name of a filter list type
func aiFilterTypeName(allowed bool) string {
	if allowed {
		return "allow"
	}
	return "deny"
}

// aiFilterFields reads the rule fields of a filter list. The model keeps each
// rule as newline separated text, so lists are joined with newlines.
func aiFilterFields(params map[string]interface{}) map[string]interface{} {
	fields := map[string]interface{}{}
	if value, ok := aiListOrString(params, "cidrs"); ok {
		fields["cidrs"] = value
	}
	if value, ok := aiListOrString(params, "ja4"); ok {
		fields["ja4Fingerprints"] = value
	}
	if value, ok := aiListOrString(params, "countries"); ok {
		fields["countryCodes"] = value
	}
	if value, ok := aiListOrString(params, "asns"); ok {
		fields["asns"] = value
	}
	if value, ok := aiListOrString(params, "headers"); ok {
		fields["headers"] = value
	}
	return fields
}

// aiListOrString reads a param given as a list or as one string, and returns
// it as newline separated text
func aiListOrString(params map[string]interface{}, key string) (string, bool) {
	switch v := params[key].(type) {
	case string:
		s := strings.TrimSpace(v)
		return s, s != ""
	case []interface{}:
		items := aiStringList(params, key)
		return strings.Join(items, "\n"), len(items) > 0
	}
	return "", false
}
