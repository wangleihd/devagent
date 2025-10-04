package scheduler

import (
	"ai_dev_team/internal/agent/base"
	"ai_dev_team/internal/task"
	"ai_dev_team/pkg/logger"
	"sort"
	"time"
)

// TaskScheduler 任务调度器
type TaskScheduler struct {
	agents     map[string]base.Agent
	taskManager *task.Manager
	agentSkills map[string][]string  // Agent技能映射
	agentLoad   map[string]int       // Agent当前负载
}

// NewTaskScheduler 创建任务调度器
func NewTaskScheduler(taskManager *task.Manager) *TaskScheduler {
	return &TaskScheduler{
		agents:      make(map[string]base.Agent),
		taskManager: taskManager,
		agentSkills: make(map[string][]string),
		agentLoad:   make(map[string]int),
	}
}

// RegisterAgent 注册Agent
func (s *TaskScheduler) RegisterAgent(agent base.Agent, skills []string) {
	name := agent.GetName()
	s.agents[name] = agent
	s.agentSkills[name] = skills
	s.agentLoad[name] = 0
}

// AssignTask 智能分配任务
func (s *TaskScheduler) AssignTask(t task.Task) (string, error) {
	logger.Printf("开始为任务 %s 分配最佳Agent", t.ID)
	
	// 分析任务所需技能
	requiredSkills := analyzeTaskSkills(t)
	
	// 获取所有可用Agent
	candidates := s.getQualifiedAgents(requiredSkills)
	
	if len(candidates) == 0 {
		logger.Printf("没有找到适合任务 %s 的Agent", t.ID)
		return "", nil
	}
	
	// 对候选Agent进行评分
	scoredAgents := s.scoreAgents(candidates, requiredSkills, t)
	
	// 选择得分最高的Agent
	bestAgent := scoredAgents[0].agentName
	
	// 更新Agent负载
	s.agentLoad[bestAgent]++
	
	logger.Printf("任务 %s 分配给 %s", t.ID, bestAgent)
	return bestAgent, nil
}

// 分析任务所需技能
func analyzeTaskSkills(t task.Task) []string {
	var skills []string
	
	// 根据任务描述分析所需技能
	if strings.Contains(t.Description, "Flutter") || 
	   strings.Contains(t.Description, "代码") ||
	   strings.Contains(t.Description, "实现") {
		skills = append(skills, "flutter", "coding", "development")
	}
	
	if strings.Contains(t.Description, "UI") || 
	   strings.Contains(t.Description, "界面") ||
	   strings.Contains(t.Description, "设计") {
		skills = append(skills, "ui_design", "ux", "design")
	}
	
	if strings.Contains(t.Description, "测试") || 
	   strings.Contains(t.Description, "Bug") ||
	   strings.Contains(t.Description, "验证") {
		skills = append(skills, "testing", "qa", "bug_fixing")
	}
	
	if strings.Contains(t.Description, "需求") || 
	   strings.Contains(t.Description, "功能") {
		skills = append(skills, "product_design", "requirements")
	}
	
	if strings.Contains(t.Description, "审查") || 
	   strings.Contains(t.Description, "代码质量") {
		skills = append(skills, "code_review", "quality_assurance")
	}
	
	return skills
}

// 获取符合技能要求的Agent
func (s *TaskScheduler) getQualifiedAgents(requiredSkills []string) []string {
	var candidates []string
	
	for agentName, skills := range s.agentSkills {
		matchCount := 0
		for _, reqSkill := range requiredSkills {
			for _, agentSkill := range skills {
				if reqSkill == agentSkill {
					matchCount++
					break
				}
			}
		}
		
		// 至少匹配一项技能
		if matchCount > 0 {
			candidates = append(candidates, agentName)
		}
	}
	
	return candidates
}

// 为候选Agent评分
func (s *TaskScheduler) scoreAgents(candidates []string, requiredSkills []string, t task.Task) []scoredAgent {
	var scoredAgents []scoredAgent
	
	for _, agentName := range candidates {
		// 技能匹配度评分 (0-50分)
		skillScore := s.calculateSkillScore(agentName, requiredSkills)
		
		// 负载评分 (0-30分) - 负载越低得分越高
		loadScore := 30 - min(s.agentLoad[agentName]*5, 30)
		
		// 历史表现评分 (0-20分)
		performanceScore := s.calculatePerformanceScore(agentName, t)
		
		// 总分
		totalScore := skillScore + loadScore + performanceScore
		
		scoredAgents = append(scoredAgents, scoredAgent{
			agentName: agentName,
			score:     totalScore,
		})
	}
	
	// 按分数排序
	sort.Slice(scoredAgents, func(i, j int) bool {
		return scoredAgents[i].score > scoredAgents[j].score
	})
	
	return scoredAgents
}

// 计算技能匹配度评分
func (s *TaskScheduler) calculateSkillScore(agentName string, requiredSkills []string) int {
	if len(requiredSkills) == 0 {
		return 50
	}
	
	matchCount := 0
	agentSkills := s.agentSkills[agentName]
	
	for _, reqSkill := range requiredSkills {
		for _, agentSkill := range agentSkills {
			if reqSkill == agentSkill {
				matchCount++
				break
			}
		}
	}
	
	// 计算百分比并映射到0-50分
	percentage := float64(matchCount) / float64(len(requiredSkills))
	return int(percentage * 50)
}

// 计算历史表现评分
func (s *TaskScheduler) calculatePerformanceScore(agentName string, t task.Task) int {
	// 获取该Agent的历史任务
	pastTasks := s.taskManager.GetAgentTasks(agentName, 5) // 最近5个任务
	
	if len(pastTasks) == 0 {
		return 10 // 新Agent默认中等分数
	}
	
	// 计算平均完成时间和质量评分
	onTimeCount := 0
	qualityScore := 0
	
	for _, task := range pastTasks {
		if task.Status == "completed" && task.ActualDuration <= task.EstimatedDuration {
			onTimeCount++
		}
		qualityScore += task.QualityScore
	}
	
	// 计算准时率评分 (0-10分)
	onTimePercentage := float64(onTimeCount) / float64(len(pastTasks))
	onTimeScore := int(onTimePercentage * 10)
	
	// 计算质量评分 (0-10分)
	avgQuality := qualityScore / len(pastTasks)
	qualityScore = (avgQuality * 10) / 100 // 假设质量评分是0-100分制
	
	return onTimeScore + qualityScore
}

// 辅助结构和函数
type scoredAgent struct {
	agentName string
	score     int
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// UpdateAgentLoad 更新Agent负载
func (s *TaskScheduler) UpdateAgentLoad(agentName string, delta int) {
	if load, exists := s.agentLoad[agentName]; exists {
		newLoad := load + delta
		if newLoad < 0 {
			newLoad = 0
		}
		s.agentLoad[agentName] = newLoad
	}
}
    