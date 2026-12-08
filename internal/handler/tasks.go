package handler

import (
	"errors"
	"net/http"
	"room-mate-api/internal/apiresponse"
	"room-mate-api/internal/model"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"room-mate-api/internal/dto"
	"room-mate-api/internal/repository"
	"room-mate-api/internal/service"
)

type TaskHandler struct{ service *service.TaskService }

func NewTaskHandler(s *service.TaskService) *TaskHandler { return &TaskHandler{service: s} }

func taskIDs(c *gin.Context) (uuid.UUID, uuid.UUID, uuid.UUID, bool) {
	userID, ok := currentUserID(c)
	if !ok {
		c.Abort()
		return uuid.Nil, uuid.Nil, uuid.Nil, false
	}
	roomID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoomID)
		return uuid.Nil, uuid.Nil, uuid.Nil, false
	}
	taskID := uuid.Nil
	if c.Param("taskId") != "" {
		taskID, err = uuid.Parse(c.Param("taskId"))
		if err != nil {
			apiresponse.Error(c, apiresponse.CodeInvalidTaskID)
			return uuid.Nil, uuid.Nil, uuid.Nil, false
		}
	}
	return roomID, taskID, userID, true
}

func taskPage(c *gin.Context) (int, int, bool) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		apiresponse.Error(c, apiresponse.CodeInvalidLimit)
		return 0, 0, false
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		apiresponse.Error(c, apiresponse.CodeInvalidOffset)
		return 0, 0, false
	}
	return limit, offset, true
}

func taskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrTaskInvalid):
		apiresponse.Error(c, apiresponse.CodeTaskInvalid)
	case errors.Is(err, repository.ErrRoomMemberForbidden):
		apiresponse.Error(c, apiresponse.CodeTaskForbidden)
	case errors.Is(err, gorm.ErrRecordNotFound):
		apiresponse.Error(c, apiresponse.CodeTaskNotFound)
	case errors.Is(err, repository.ErrTaskConflict):
		apiresponse.Error(c, apiresponse.CodeTaskConflict)
	default:
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
	}
}

// @Summary Create Task
// @ID CreateTask
// @Tags Tasks
// @Produce json
// @Description Use exactly one member for one_time and omit frequency and repeatUntil. Recurring tasks require a frequency. Monthly deadlines use the original local day, clamped to the last day of short months.
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Accept json
// @Param body body dto.CreateTaskRequest true "Request body"
// @Success 201 {object} apiresponse.SuccessResponse{data=model.Task} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	roomID, _, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeTaskInvalid)
		return
	}
	task, err := h.service.Create(c.Request.Context(), roomID, userID, req)
	if err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Success(c, http.StatusCreated, task)
}

// @Summary List Tasks
// @ID ListTasks
// @Tags Tasks
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param limit query integer false "limit" minimum(1) maximum(100) default(50)
// @Param offset query integer false "offset" minimum(0) default(0)
// @Success 200 {object} apiresponse.SuccessResponse{data=handler.TaskListResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	roomID, _, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	limit, offset, ok := taskPage(c)
	if !ok {
		return
	}
	tasks, err := h.service.Repository.List(c.Request.Context(), roomID, userID, limit, offset)
	if err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Success(c, 200, TaskListResponse{Tasks: tasks})
}

// @Summary Get Task
// @ID GetTask
// @Tags Tasks
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param taskId path string true "taskId" Format(uuid)
// @Success 200 {object} apiresponse.SuccessResponse{data=model.Task} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks/{taskId} [get]
func (h *TaskHandler) Get(c *gin.Context) {
	roomID, taskID, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	task, err := h.service.Repository.Get(c.Request.Context(), roomID, taskID, userID)
	if err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Success(c, 200, task)
}

// @Summary List Occurrences
// @ID ListOccurrences
// @Tags Tasks
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param taskId path string true "taskId" Format(uuid)
// @Param limit query integer false "limit" minimum(1) maximum(100) default(50)
// @Param offset query integer false "offset" minimum(0) default(0)
// @Success 200 {object} apiresponse.SuccessResponse{data=handler.OccurrenceListResponse} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks/{taskId}/occurrences [get]
func (h *TaskHandler) Occurrences(c *gin.Context) {
	roomID, taskID, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	limit, offset, ok := taskPage(c)
	if !ok {
		return
	}
	occurrences, err := h.service.Repository.Occurrences(c.Request.Context(), roomID, taskID, userID, limit, offset)
	if err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Success(c, 200, OccurrenceListResponse{Occurrences: occurrences})
}

// @Summary Complete Turn
// @ID CompleteTurn
// @Tags Tasks
// @Produce json
// @Description An active roommate can complete or cover a pending turn. Send {} when omitting proof.
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param taskId path string true "taskId" Format(uuid)
// @Param occurrenceId path string true "occurrenceId" Format(uuid)
// @Accept json
// @Param body body dto.CompleteTaskRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse{data=model.TaskOccurrence} "Success"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks/{taskId}/occurrences/{occurrenceId}/complete [post]
func (h *TaskHandler) Complete(c *gin.Context) {
	roomID, taskID, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	occurrenceID, err := uuid.Parse(c.Param("occurrenceId"))
	if err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidOccurrenceID)
		return
	}
	var req dto.CompleteTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidCompletion)
		return
	}
	occurrence, err := h.service.Complete(c.Request.Context(), roomID, taskID, occurrenceID, userID, req)
	if err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Success(c, 200, occurrence)
}

// @Summary Set Task Status
// @ID SetTaskStatus
// @Tags Tasks
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param taskId path string true "taskId" Format(uuid)
// @Accept json
// @Param body body handler.SetStatusRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks/{taskId}/status [patch]
func (h *TaskHandler) Status(c *gin.Context) {
	roomID, taskID, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	var req SetStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil || (req.Status != "active" && req.Status != "paused" && req.Status != "archived") {
		apiresponse.Error(c, apiresponse.CodeInvalidTaskStatus)
		return
	}
	if err := h.service.Repository.UpdateStatus(c.Request.Context(), roomID, taskID, userID, req.Status, time.Now()); err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Message(c, "OK")
}

// @Summary Replace Roster
// @ID ReplaceRoster
// @Tags Tasks
// @Produce json
// @Security BearerAuth
// @Param id path string true "id" Format(uuid)
// @Param taskId path string true "taskId" Format(uuid)
// @Accept json
// @Param body body handler.RosterRequest true "Request body"
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 401 {object} apiresponse.ErrorResponse "Missing or invalid authorization header (code 1002)"
// @Failure default {object} apiresponse.ErrorResponse "Application error"
// @Router /api/v1/rooms/{id}/tasks/{taskId}/members [put]
func (h *TaskHandler) Members(c *gin.Context) {
	roomID, taskID, userID, ok := taskIDs(c)
	if !ok {
		return
	}
	var req RosterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apiresponse.CodeInvalidRoster)
		return
	}
	if err := h.service.ReplaceMembers(c.Request.Context(), roomID, taskID, userID, req.MemberIDs); err != nil {
		taskError(c, err)
		return
	}
	apiresponse.Message(c, "OK")
}

type SetStatusRequest struct {
	Status string `json:"status" validate:"required" enums:"active,paused,archived"`
}

type RosterRequest struct {
	MemberIDs []uuid.UUID `json:"memberIds" validate:"required"`
}

type TaskListResponse struct {
	Tasks []model.Task `json:"tasks" validate:"required"`
}

type OccurrenceListResponse struct {
	Occurrences []model.TaskOccurrence `json:"occurrences" validate:"required"`
}
