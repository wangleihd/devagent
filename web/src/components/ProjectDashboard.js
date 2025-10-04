import React, { useState, useEffect } from 'react';
import { 
  LineChart, Line, BarChart, Bar, PieChart, Pie, Cell,
  XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer
} from 'recharts';
import { 
  Card, CardHeader, CardTitle, CardContent, CardFooter,
  Grid, Box, Typography, List, ListItem, ListItemText,
  Chip, CircularProgress, Tabs, Tab, Divider
} from '@mui/material';
import { 
  Assignment, People, Timeline, CheckCircle, 
  Warning, Error, Message, Code, Build
} from '@mui/icons-material';
import { getProjectStatus, getTaskHistory, getMessageHistory } from '../services/api';

// 项目仪表盘组件
const ProjectDashboard = () => {
  const [projectStatus, setProjectStatus] = useState(null);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState(0);
  const [messageHistory, setMessageHistory] = useState([]);
  
  // 颜色配置
  const COLORS = {
    completed: '#4caf50',
    inProgress: '#2196f3',
    blocked: '#ff9800',
    todo: '#f5f5f5',
    error: '#f44336'
  };
  
  // 加载项目状态数据
  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const statusData = await getProjectStatus();
        setProjectStatus(statusData);
        
        // 获取消息历史
        const messages = await getMessageHistory(50);
        setMessageHistory(messages);
      } catch (error) {
        console.error('获取项目数据失败:', error);
      } finally {
        setLoading(false);
      }
    };
    
    fetchData();
    
    // 定时刷新数据
    const interval = setInterval(fetchData, 10000);
    return () => clearInterval(interval);
  }, []);
  
  // 处理Tab切换
  const handleTabChange = (event, newValue) => {
    setActiveTab(newValue);
  };
  
  // 准备任务状态图表数据
  const getTaskStatusData = () => {
    if (!projectStatus) return [];
    
    return [
      { name: '已完成', value: projectStatus.completed_tasks, color: COLORS.completed },
      { name: '进行中', value: projectStatus.in_progress_tasks, color: COLORS.inProgress },
      { name: '阻塞', value: projectStatus.blocked_tasks, color: COLORS.blocked },
      { name: '待处理', value: projectStatus.total_tasks - 
          (projectStatus.completed_tasks + projectStatus.in_progress_tasks + projectStatus.blocked_tasks), 
        color: COLORS.todo }
    ];
  };
  
  // 准备Agent负载图表数据
  const getAgentLoadData = () => {
    if (!projectStatus || !projectStatus.agent_load) return [];
    
    return Object.entries(projectStatus.agent_load).map(([name, load]) => ({
      name,
      负载: load
    }));
  };
  
  // 格式化Agent状态
  const getAgentStatusChips = () => {
    if (!projectStatus || !projectStatus.agent_status) return null;
    
    return Object.entries(projectStatus.agent_status).map(([name, status]) => (
      <Chip 
        key={name}
        label={name}
        color={status === 'active' ? 'success' : 'default'}
        size="small"
        style={{ margin: '0 4px 4px 0' }}
      />
    ));
  };
  
  // 渲染消息历史
  const renderMessageHistory = () => {
    if (messageHistory.length === 0) {
      return <Typography>暂无消息记录</Typography>;
    }
    
    return (
      <List sx={{ maxHeight: 400, overflow: 'auto' }}>
        {messageHistory.slice().reverse().map((msg, index) => (
          <React.Fragment key={index}>
            <ListItem alignItems="flex-start">
              <ListItemText
                primary={`${msg.from} → ${msg.to}`}
                secondary={
                  <>
                    <Typography component="span" variant="body2" color="textPrimary">
                      {new Date(msg.timestamp).toLocaleTimeString()}
                    </Typography>
                    <br />
                    {msg.content}
                    {msg.task_id && (
                      <Chip 
                        size="small" 
                        label={`任务: ${msg.task_id}`} 
                        color="primary" 
                        sx={{ mt: 1 }}
                      />
                    )}
                  </>
                }
              />
            </ListItem>
            <Divider variant="inset" component="li" />
          </React.Fragment>
        ))}
      </List>
    );
  };
  
  if (loading) {
    return (
      <Box display="flex" justifyContent="center" alignItems="center" minHeight="500px">
        <CircularProgress />
      </Box>
    );
  }
  
  return (
    <Box p={3}>
      <Typography variant="h4" gutterBottom>项目仪表盘</Typography>
      
      <Grid container spacing={3}>
        {/* 项目概览卡片 */}
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardHeader title="总任务数" icon={<Assignment />} />
            <CardContent>
              <Typography variant="h3">{projectStatus.total_tasks}</Typography>
            </CardContent>
          </Card>
        </Grid>
        
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardHeader title="已完成任务" icon={<CheckCircle />} />
            <CardContent>
              <Typography variant="h3" color="success.main">
                {projectStatus.completed_tasks}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardHeader title="进行中任务" icon={<Build />} />
            <CardContent>
              <Typography variant="h3" color="primary.main">
                {projectStatus.in_progress_tasks}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardHeader title="阻塞任务" icon={<Warning />} />
            <CardContent>
              <Typography variant="h3" color="warning.main">
                {projectStatus.blocked_tasks}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        
        {/* Agent状态 */}
        <Grid item xs={12}>
          <Card>
            <CardHeader title="Agent状态" icon={<People />} />
            <CardContent>
              <Box mb={2}>
                {getAgentStatusChips()}
              </Box>
              
              <Box height={300}>
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={getAgentLoadData()}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="name" />
                    <YAxis />
                    <Tooltip />
                    <Legend />
                    <Bar dataKey="负载" fill="#8884d8" />
                  </BarChart>
                </ResponsiveContainer>
              </Box>
            </CardContent>
          </Card>
        </Grid>
        
        {/* 任务状态图表 */}
        <Grid item xs={12} md={6}>
          <Card>
            <CardHeader title="任务状态分布" icon={<Timeline />} />
            <CardContent>
              <Box height={300} display="flex" justifyContent="center">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={getTaskStatusData()}
                      cx="50%"
                      cy="50%"
                      labelLine={false}
                      outerRadius={100}
                      fill="#8884d8"
                      dataKey="value"
                      label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
                    >
                      {getTaskStatusData().map((entry, index) => (
                        <Cell key={`cell-${index}`} fill={entry.color} />
                      ))}
                    </Pie>
                    <Tooltip />
                  </PieChart>
                </ResponsiveContainer>
              </Box>
            </CardContent>
          </Card>
        </Grid>
        
        {/* 活动和消息 */}
        <Grid item xs={12} md={6}>
          <Card>
            <CardHeader title="Agent交互历史" icon={<Message />} />
            <CardContent>
              {renderMessageHistory()}
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
};

export default ProjectDashboard;
    