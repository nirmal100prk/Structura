package handler

import (
	"golang-test/internal/models"
	"golang-test/pkg/common"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateProperty(c *gin.Context) {

	log.Println("CreateProperty - started")
	ctx := c.Request.Context()
	var req models.CreatePropertyRequest
	var response models.CreatePropertyResponse

	err := common.ValidateRequest(c, &req)
	if err != nil {
		response.Message = err.Error()
		c.JSON(http.StatusBadRequest, response)
		return
	}

	resp, err := h.services.CreateProperty(ctx, req)
	if err != nil {
		response.Message = err.Error()
		c.JSON(http.StatusBadRequest, response)
		return
	}

	if resp.PropertyId != 0 {
		resp.Message = "property created successfully"
	}
	c.JSON(http.StatusOK, resp)
	log.Println("CreateProperty - completed successfully")
}

func (h *Handler) UpdateProperty(c *gin.Context) {

	log.Println("UpdateProperty - started")
	ctx := c.Request.Context()
	var req models.UpdatePropertyRequest
	var response models.UpdatePropertyResponse

	err := common.ValidateRequest(c, &req)
	if err != nil {
		response.Message = err.Error()
		c.JSON(http.StatusBadRequest, response)
		return
	}

	resp, err := h.services.UpdateProperty(ctx, req)
	if err != nil {
		response.Message = "operation failed"
		c.JSON(http.StatusBadRequest, response)
		return
	}

	c.JSON(http.StatusOK, resp)
	log.Println("UpdateProperty - completed successfully")
}
