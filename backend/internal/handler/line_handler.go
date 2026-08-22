package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/service"
	"sterile-packaging-release-control/backend/internal/util"
)

type LineHandler struct{ service service.LineService }

func NewLineHandler(lineService service.LineService) *LineHandler {
	return &LineHandler{service: lineService}
}

func LineHandlerReady(handler *LineHandler) bool { return handler != nil }

func (h *LineHandler) canCreate() bool { return LineHandlerReady(h) }

func (h *LineHandler) List(c *gin.Context) {
	var query dto.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.RespondError(c, util.BadRequest(err.Error()))
		return
	}
	result, err := h.service.List(c.Request.Context(), query)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusOK, result)
}

func (h *LineHandler) Get(c *gin.Context) {
	id, ok := util.ParseID(c)
	if !ok {
		return
	}
	line, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusOK, line)
}

func (h *LineHandler) Create(c *gin.Context) {
	if !h.canCreate() { util.RespondError(c, util.BadRequest("产线服务不可用")); return }
	var input dto.CreateLineRequest
	if !util.BindJSON(c, &input) {
		return
	}
	line, err := h.service.Create(c.Request.Context(), ActorFromContext(c), input)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusCreated, line)
}

func (h *LineHandler) Update(c *gin.Context) {
	id, ok := util.ParseID(c)
	if !ok {
		return
	}
	var input dto.UpdateLineRequest
	if !util.BindJSON(c, &input) {
		return
	}
	line, err := h.service.Update(c.Request.Context(), ActorFromContext(c), id, input)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusOK, line)
}
