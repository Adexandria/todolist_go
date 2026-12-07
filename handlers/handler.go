package handlers

import (
	"SM/models"
	"SM/repositories/Utilities"
	"SM/services"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Service services.TaskService
	Log     *slog.Logger
}

// Constructor function to instantiate with the TaskService dependency injected
func TaskHandler(service services.TaskService, jsonHandler *slog.JSONHandler) *Handler {
	return &Handler{
		Service: service,
		Log:     slog.New(jsonHandler),
	}
}

// Handler method to retrieve a task by its ID
func (h *Handler) GetTaskById(c *gin.Context) {
	id := c.Param("id")
	val, _ := strconv.Atoi(id)

	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	currentTask := h.Service.GetTaskById(userId, val)
	if currentTask == (models.TaskDTO{}) {
		c.JSON(http.StatusNotFound, services.NotFoundResult("Task Not Found"))
		return
	}
	if currentTask.Description != "" {
		text := currentTask.Name + ":" + currentTask.Description
		summarizedText, err := services.GetSummarizer(text)
		if err != nil {
			h.Log.Warn("Error getting summarizer for task %s", id)
		}
		newSummarizedTask := models.TaskAIDTO{
			ID:          currentTask.ID,
			Name:        currentTask.Name,
			Description: currentTask.Description,
			Summary:     summarizedText,
			CreatedDate: currentTask.CreatedDate,
			DueDate:     currentTask.DueDate,
		}
		c.JSON(http.StatusOK, newSummarizedTask)
		return
	}

	c.JSON(http.StatusOK, services.SuccessDataResult(currentTask))
}

// Handler method to create a new task
func (h *Handler) CreateTask(c *gin.Context) {
	var createTaskDTO models.CreateTaskDTO
	if err := c.ShouldBind(&createTaskDTO); err != nil {
		c.JSON(http.StatusBadRequest, services.BadRequestResult(err.Error()))
		return

	}

	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	newId, er := h.Service.CreateTask(userId, &createTaskDTO)
	if er != "" {
		c.JSON(http.StatusBadRequest, services.BadRequestResult(er))
		return
	}

	c.JSON(http.StatusOK, services.SuccessDataResult[uint](newId))

}

// Handler method to update an existing task by its ID
func (h *Handler) UpdateTask(c *gin.Context) {
	var updateTaskDTO models.UpdateTaskDTO
	if err := c.ShouldBind(&updateTaskDTO); err != nil {
		c.JSON(http.StatusBadRequest, services.BadRequestResult(err.Error()))
		return
	}
	id := c.Param("id")
	val, _ := strconv.Atoi(id)

	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	currentTask := h.Service.GetTaskById(userId, val)
	if currentTask == (models.TaskDTO{}) {
		c.JSON(http.StatusNotFound, services.NotFoundResult("Task Not Found"))
		return

	}
	isUpdated := h.Service.UpdateTask(userId, val, &updateTaskDTO)
	if isUpdated {
		c.JSON(http.StatusOK, services.SuccessResult())
		return
	}
	c.JSON(http.StatusBadRequest, services.BadRequestResult("Failed to update task"))
}

// Handler method to delete a task by its ID
func (h *Handler) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	val, _ := strconv.Atoi(id)

	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	currentTask := h.Service.GetTaskById(userId, val)
	if currentTask == (models.TaskDTO{}) {
		c.JSON(http.StatusNotFound, services.NotFoundResult("Task Not Found"))
		return

	}
	isDeleted := h.Service.DeleteTask(userId, val)
	if isDeleted {
		c.JSON(http.StatusOK, services.SuccessResult())
		return

	}
	c.JSON(http.StatusBadRequest, services.BadRequestResult("Failed to delete task"))
}

// Handler method to retrieve all tasks with pagination
func (h *Handler) GetAllTasks(c *gin.Context) {
	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))

	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	allTasks := h.Service.GetAllTasks(userId, page, pageSize)

	c.JSON(http.StatusOK, services.SuccessDataResult(allTasks))
}

// Handler method to filter tasks based on query parameters such as year, month, and day
func (h *Handler) FilterTasks(c *gin.Context) {

	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	year := c.Query("year")
	month := c.Query("month")
	day := c.Query("day")

	if year != "" && month != "" && day != "" {
		y, _ := strconv.Atoi(year)
		m, _ := strconv.Atoi(month)
		d, _ := strconv.Atoi(day)
		tasks := h.Service.GetTaskByCreatedDate(userId, d, m, y, page, pageSize)
		c.JSON(http.StatusOK, services.SuccessDataResult(tasks))
		return
	}

	if year != "" && month != "" {
		y, _ := strconv.Atoi(year)
		m, _ := strconv.Atoi(month)
		tasks := h.Service.GetTaskByMonthAndYear(userId, m, y, page, pageSize)
		c.JSON(http.StatusOK, services.SuccessDataResult(tasks))
		return
	}

	if year != "" {
		y, _ := strconv.Atoi(year)
		tasks := h.Service.GetTaskByYear(userId, y, page, pageSize)
		c.JSON(http.StatusOK, services.SuccessDataResult(tasks))
		return

	}

	tasks := h.Service.GetAllTasks(userId, page, pageSize)
	c.JSON(http.StatusOK, services.SuccessDataResult(tasks))
}

// Handler method to search for tasks by name with pagination
func (h *Handler) SearchByTask(c *gin.Context) {
	claimsString, _ := c.Get("claims")
	claims := claimsString.(*Utilities.IdentityClaim)
	userId := claims.Id

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	name := c.Query("name")

	tasks := h.Service.SearchTaskByName(userId, name, page, pageSize)

	c.JSON(http.StatusOK, services.SuccessDataResult[models.PaginatedDTO](tasks))

}
