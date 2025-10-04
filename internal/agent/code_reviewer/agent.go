package code_reviewer

import (
	"ai_dev_team/internal/agent/base"
	"ai_dev_team/internal/mcp"
	"ai_dev_team/internal/task"
	"ai_dev_team/internal/vcs"
	"ai_dev_team/pkg/code_quality"
	"ai_dev_team/pkg/logger"
	"fmt"
	"strings"
)

// CodeReviewer 代码审查Agent
type CodeReviewer struct {
	*base.BaseAgent
	githubClient *vcs.GitHubClient
	qualityChecker *code_quality.Checker
}

// NewCodeReviewer 创建代码审查Agent
func NewCodeReviewer(
	name string,
	msgBus base.MessageBus,
	taskMgr *task.Manager,
	mcpConfig base.MCPConfig,
	githubClient *vcs.GitHubClient,
) *CodeReviewer {
	return &CodeReviewer{
		BaseAgent:      base.NewBaseAgent(name, "code_reviewer", msgBus, taskMgr, mcpConfig),
		githubClient:   githubClient,
		qualityChecker: code_quality.NewChecker(),
	}
}

// HandleMessage 处理消息
func (cr *CodeReviewer) HandleMessage(msg mcp.Message) error {
	logger.Printf("[%s] 收到来自 %s 的消息: %s (任务: %s)", cr.GetName(), msg.From, msg.Content, msg.TaskID)
	
	switch msg.Type {
	case mcp.MessageTypeRequest:
		return cr.handleRequest(msg)
	case mcp.MessageTypeResponse:
		return cr.handleResponse(msg)
	default:
		logger.Printf("[%s] 未知消息类型: %s", cr.GetName(), msg.Type)
	}
	
	return nil
}

// 处理代码审查请求
func (cr *CodeReviewer) handleRequest(msg mcp.Message) error {
	// 提取任务ID和代码信息
	parts := strings.SplitN(msg.Content, "|", 2)
	if len(parts) < 2 {
		return fmt.Errorf("无效的代码审查请求格式")
	}
	
	taskID := parts[0]
	codeInfo := parts[1]
	
	// 获取任务详情
	t, err := cr.TaskManager.GetTask(taskID)
	if err != nil {
		return err
	}
	
	// 执行代码审查
	reviewResult, err := cr.reviewCode(codeInfo, taskID)
	if err != nil {
		return err
	}
	
	// 更新任务状态
	t.AddComment(fmt.Sprintf("代码审查结果: %s", reviewResult.Summary))
	cr.TaskManager.UpdateTask(t)
	
	// 发送审查结果
	if reviewResult.HasIssues {
		// 有问题，返回给开发工程师修复
		return cr.SendMessage("开发工程师", 
			fmt.Sprintf("代码审查发现问题: %s", reviewResult.Details), taskID)
	} else {
		// 审查通过，通知测试工程师进行测试
		return cr.SendMessage("测试工程师", 
			fmt.Sprintf("代码审查通过，可以进行测试: %s", reviewResult.Summary), taskID)
	}
}

// 处理响应消息
func (cr *CodeReviewer) handleResponse(msg mcp.Message) error {
	logger.Printf("[%s] 收到响应: %s", cr.GetName(), msg.Content)
	return nil
}

// 执行代码审查
func (cr *CodeReviewer) reviewCode(codeInfo, taskID string) (*code_quality.ReviewResult, error) {
	// 从GitHub获取最新代码
	if cr.githubClient != nil {
		code, err := cr.githubClient.GetLatestCodeForTask(taskID)
		if err != nil {
			logger.Printf("[%s] 获取代码失败: %v，使用消息中的代码信息", cr.GetName(), err)
		} else {
			codeInfo = code
		}
	}
	
	// 执行代码质量检查
	result := cr.qualityChecker.CheckFlutterCode(codeInfo)
	
	// 记录审查结果
	logger.Printf("[%s] 代码审查完成: %s，发现 %d 个问题", 
		cr.GetName(), taskID, len(result.Issues))
	
	return result, nil
}
    