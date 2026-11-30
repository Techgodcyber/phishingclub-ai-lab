package controller

import (
	"github.com/gin-gonic/gin"
)

// GetAIKeyStatus reports where the key for an AI provider comes from
func (a *AIAssistant) GetAIKeyStatus(c *gin.Context) {
	session, _, ok := a.handleSession(c)
	if !ok {
		return
	}
	status, err := a.OptionService.GetAIAPIKeyStatus(c.Request.Context(), session, c.Param("provider"))
	if ok := a.handleErrors(c, err); !ok {
		return
	}
	a.Common.Response.OK(c, status)
}

// SetAIKey saves the key for an AI provider in the dashboard. The key is write only
// and is never returned.
func (a *AIAssistant) SetAIKey(c *gin.Context) {
	session, _, ok := a.handleSession(c)
	if !ok {
		return
	}
	var req struct {
		Key string `json:"key"`
	}
	if ok := a.handleParseRequest(c, &req); !ok {
		return
	}
	err := a.OptionService.SetAIAPIKey(c.Request.Context(), session, c.Param("provider"), req.Key)
	if ok := a.handleErrors(c, err); !ok {
		return
	}
	a.Common.Response.OK(c, gin.H{})
}

// ClearAIKey removes the key saved in the dashboard, so the environment variable is used again
func (a *AIAssistant) ClearAIKey(c *gin.Context) {
	session, _, ok := a.handleSession(c)
	if !ok {
		return
	}
	err := a.OptionService.ClearAIAPIKey(c.Request.Context(), session, c.Param("provider"))
	if ok := a.handleErrors(c, err); !ok {
		return
	}
	a.Common.Response.OK(c, gin.H{})
}
