package api

import (
	"ai_dev_team/internal/message_bus"
	"ai_dev_team/internal/task"
	"encoding/json"
	"net/http"
	"strconv"
)

// APIHandler API处理器
type APIHandler struct {
	taskManager *task.Manager
	msgBus      *message_bus.MessageBus
}

// NewAPIHandler 创建API处理器
func NewAPIHandler(taskManager *task.Manager, msgBus *message_bus.MessageBus) *APIHandler {
	return &APIHandler{
		taskManager: taskManager,
		msgBus:      msgBus,
	}
}

// GetAllTasks 获取所有任务
func (h *APIHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	tasks, err := h.taskManager.GetAllTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	json.NewEncoder(w).Encode(tasks)
}

// GetTask 获取单个任务详情
func (h *APIHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	taskID := r.URL.Query().Get("id")
	if taskID == "" {
		http.Error(w, "任务ID不能为空", http.StatusBadRequest)
		return
	}
	
	t, err := h.taskManager.GetTask(taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	
	json.NewEncoder(w).Encode(t)
}

// GetProjectStatus 获取项目状态概览
func (h *APIHandler) GetProjectStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// 获取任务统计
	total, err := h.taskManager.CountTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	completed, err := h.taskManager.CountTasksByStatus("completed")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	inProgress, err := h.taskManager.CountTasksByStatus("in_progress")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	blocked, err := h.taskManager.CountTasksByStatus("blocked")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	// 获取Agent状态
	agents := h.msgBus.GetAgentsStatus()
	
	// 构建状态响应
	status := struct {
		TotalTasks    int                    `json:"total_tasks"`
		Completed     int                    `json:"completed_tasks"`
		InProgress    int                    `json:"in_progress_tasks"`
		Blocked       int                    `json:"blocked_tasks"`
		AgentStatus   map[string]string      `json:"agent_status"`
		AgentLoad     map[string]int         `json:"agent_load"`
	}{
		TotalTasks:    total,
		Completed:     completed,
		InProgress:    inProgress,
		Blocked:       blocked,
		AgentStatus:   agents.Status,
		AgentLoad:     agents.Load,
	}
	
	json.NewEncoder(w).Encode(status)
}

// GetMessageHistory 获取消息历史
func (h *APIHandler) GetMessageHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	limitStr := r.URL.Query().Get("limit")
	limit := 100 // 默认限制
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}
	
	messages := h.msgBus.GetMessageHistory(limit)
	json.NewEncoder(w).Encode(messages)
}

// GetTaskHistory 获取任务历史
func (h *APIHandler) GetTaskHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	taskID := r.URL.Query().Get("task_id")
	if taskID == "" {
		http.Error(w, "任务ID不能为空", http.StatusBadRequest)
		return
	}
	
	history, err := h.taskManager.GetTaskHistory(taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	
	json.NewEncoder(w).Encode(history)
}
    