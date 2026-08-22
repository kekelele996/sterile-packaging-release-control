package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sterile-packaging-release-control/backend/internal/repository"
	"sterile-packaging-release-control/backend/internal/service"
	"sterile-packaging-release-control/backend/internal/util"
)

type AuditHandler struct{ service service.AuditService }

func NewAuditHandler(auditService service.AuditService) *AuditHandler {
	return &AuditHandler{service: auditService}
}

func AuditHandlerReady(handler *AuditHandler) bool { return handler != nil }

func (h *AuditHandler) List(c *gin.Context) {
	if !AuditHandlerReady(h) {
		util.RespondError(c, util.BadRequest("审计服务不可用"))
		return
	}
	var filter repository.AuditFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		util.RespondError(c, util.BadRequest(err.Error()))
		return
	}
	result, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusOK, result)
}
