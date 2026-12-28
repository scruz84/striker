package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
)

// Maintenance mode (openspec/specs/maintenance-mode): who gets in while it is active, and the admin
// panel's endpoints.

// ErrMaintenance refuses the sign-in of a user who is not an admin during maintenance.
var ErrMaintenance = errors.New("the game is under maintenance")

// RespondMaintenance refuses a request during maintenance. A 503 and not a 401 or a 403, which the
// app reads as "signed out".
func RespondMaintenance(c *gin.Context, state common.MaintenanceState) {
	c.Header("Retry-After", strconv.Itoa(max(state.SecondsLeft, 10)))
	c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
		"code": "maintenance", "endsAt": state.EndsAt, "secondsLeft": state.SecondsLeft, "overdue": state.Overdue,
	})
}

// MaintenanceGate lets only admins through while maintenance is active. It runs after the JWT check
// and before ActivityMiddleware.
func MaintenanceGate(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		state := dbCtx.Maintenance.State()
		if state.Active && !isAdminRequest(c, dbCtx) {
			RespondMaintenance(c, state)
			return
		}
		c.Next()
	}
}

// isAdminRequest reports whether a signed-in admin makes the request; false on any error.
func isAdminRequest(c *gin.Context, dbCtx *common.DatabaseContext) bool {
	userId := GetUserIdFromCookie(c)
	if userId == nil {
		return false
	}
	isAdmin, err := common.IsUserAdmin(dbCtx, *userId)
	return err == nil && isAdmin
}

// refuseSignIn returns ErrMaintenance when maintenance is active and email, whose identity is
// already verified, is not an admin's.
func refuseSignIn(dbCtx *common.DatabaseContext, email string, adminByConfig bool) error {
	if !dbCtx.Maintenance.State().Active || adminByConfig {
		return nil
	}
	userId, err := common.GetUserIdByEmail(email, dbCtx)
	if err != nil {
		return ErrMaintenance
	}
	if isAdmin, err := common.IsUserAdmin(dbCtx, userId); err != nil || !isAdmin {
		return ErrMaintenance
	}
	return nil
}

// RefuseDuringMaintenance answers 409 to the admin actions that run the engine's work, which is
// paused during maintenance.
func RefuseDuringMaintenance(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if dbCtx.Maintenance.State().Active {
			c.AbortWithStatusJSON(http.StatusConflict, GetError(0, "not available during maintenance"))
			return
		}
		c.Next()
	}
}

// MaintenanceStatusHandler is public: whether players are kept out, and until when.
func MaintenanceStatusHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, dbCtx.Maintenance.State())
	}
}

// AdminStorageHandler answers with the database's size and what takes it. ?fresh=true skips the
// cached measurement.
func AdminStorageHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	cache := &common.StorageInfoCache{}
	return func(c *gin.Context) {
		info, err := cache.Get(dbCtx, c.Query("fresh") == "true")
		if err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, info)
	}
}

// How many tasks and past maintenances the panel shows.
const (
	maintenanceTasksShown   = 10
	maintenanceWindowsShown = 5
)

type adminMaintenanceResponse struct {
	common.MaintenanceState
	Tasks   []common.MaintenanceTask   `json:"tasks"`
	Windows []common.MaintenanceWindow `json:"windows"`
}

// AdminMaintenanceHandler answers with the maintenance's state, its tasks and the last ones.
func AdminMaintenanceHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var response adminMaintenanceResponse
		var err error
		if response.MaintenanceState, err = common.GetMaintenanceState(c.Request.Context(), dbCtx); err != nil {
			respondInternalError(c, err)
			return
		}
		if response.Tasks, err = common.GetMaintenanceTasks(dbCtx, maintenanceTasksShown); err != nil {
			respondInternalError(c, err)
			return
		}
		if response.Windows, err = common.GetMaintenanceWindows(dbCtx, maintenanceWindowsShown); err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, response)
	}
}

// AdminMaintenanceFixturesHandler counts the matches that kick off within ?minutes=, the ones a
// maintenance that long would delay. Apart from AdminMaintenanceHandler because it reads the match
// tables, which a compaction blocks.
func AdminMaintenanceFixturesHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		minutes, err := strconv.Atoi(c.Query("minutes"))
		if err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "minutes is required"))
			return
		}
		fixtures, err := common.CountFixturesDue(dbCtx, minutes)
		if err != nil {
			respondMaintenanceError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"fixtures": fixtures})
	}
}

// respondMaintenanceError maps the errors of common's maintenance functions to a status.
func respondMaintenanceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, common.ErrInvalidMaintenanceMinutes), errors.Is(err, common.ErrInvalidMaintenanceTask):
		c.JSON(http.StatusBadRequest, GetError(0, err.Error()))
	case errors.Is(err, common.ErrMaintenanceActive), errors.Is(err, common.ErrMaintenanceNotActive):
		c.JSON(http.StatusConflict, GetError(0, err.Error()))
	case errors.Is(err, common.ErrMaintenanceTaskNotFound):
		c.JSON(http.StatusNotFound, GetError(0, err.Error()))
	default:
		respondInternalError(c, err)
	}
}

type maintenanceMinutesRequest struct {
	Minutes int `json:"minutes"`
}

// changeMaintenance answers a change of the maintenance itself: this process applies it at once, the
// others within common.MaintenanceWatchInterval.
func changeMaintenance(c *gin.Context, dbCtx *common.DatabaseContext, err error) {
	if err == nil {
		err = dbCtx.Maintenance.Refresh(dbCtx)
	}
	if err != nil {
		respondMaintenanceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dbCtx.Maintenance.State())
}

// AdminStartMaintenanceHandler starts a maintenance of the given minutes.
func AdminStartMaintenanceHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req maintenanceMinutesRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "minutes is required"))
			return
		}
		changeMaintenance(c, dbCtx, common.StartMaintenance(dbCtx, req.Minutes, GetUserIdFromCookie(c)))
	}
}

// AdminSetMaintenanceEndHandler moves the end to the given minutes from now.
func AdminSetMaintenanceEndHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req maintenanceMinutesRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "minutes is required"))
			return
		}
		changeMaintenance(c, dbCtx, common.SetMaintenanceEnd(dbCtx, req.Minutes))
	}
}

// AdminEndMaintenanceHandler ends the maintenance now, cancelling its tasks.
func AdminEndMaintenanceHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		changeMaintenance(c, dbCtx, common.EndMaintenance(dbCtx))
	}
}

type maintenanceTaskRequest struct {
	Kind string `json:"kind"`
	common.MaintenanceTaskParams
}

// AdminQueueMaintenanceTaskHandler queues a cleanup or a compaction, which the engine runs in the
// background.
func AdminQueueMaintenanceTaskHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req maintenanceTaskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			respondMaintenanceError(c, common.ErrInvalidMaintenanceTask)
			return
		}
		id, err := common.QueueMaintenanceTask(dbCtx, req.Kind, req.MaintenanceTaskParams)
		if err != nil {
			respondMaintenanceError(c, err)
			return
		}
		c.JSON(http.StatusAccepted, gin.H{"id": id})
	}
}

// AdminCancelMaintenanceTaskHandler cancels a queued or running task.
func AdminCancelMaintenanceTaskHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskId, err := common.StringToInt64(c.Param(ID))
		if err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "invalid task id"))
			return
		}
		if err := common.CancelMaintenanceTask(dbCtx, taskId); err != nil {
			respondMaintenanceError(c, err)
			return
		}
		c.JSON(http.StatusAccepted, common.HttpResponse{Message: "task cancelled"})
	}
}
