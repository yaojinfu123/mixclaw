package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>MixClaw Agent</title>
    <style id="theme-styles">
        :root {
            --bg-primary: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            --bg-secondary: rgba(0,0,0,0.3);
            --bg-tertiary: #0f3460;
            --text-primary: #eee;
            --text-secondary: #888;
            --accent: #00d9ff;
            --accent-hover: #00b8d9;
            --border: rgba(0,217,255,0.3);
            --success: #00ff88;
            --error: #ff6b6b;
            --code-bg: #0a0a0a;
        }
        
        [data-theme="light"] {
            --bg-primary: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
            --bg-secondary: rgba(255,255,255,0.9);
            --bg-tertiary: #ffffff;
            --text-primary: #333;
            --text-secondary: #666;
            --accent: #0066cc;
            --accent-hover: #0052a3;
            --border: rgba(0,102,204,0.3);
            --success: #00c853;
            --error: #ff1744;
            --code-bg: #f5f5f5;
        }
        
        [data-theme="purple"] {
            --bg-primary: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            --bg-secondary: rgba(102,126,234,0.2);
            --bg-tertiary: rgba(118,75,162,0.3);
            --text-primary: #f0f0ff;
            --text-secondary: #c4b5fd;
            --accent: #a78bfa;
            --accent-hover: #8b5cf6;
            --border: rgba(167,139,250,0.5);
            --success: #34d399;
            --error: #f87171;
            --code-bg: rgba(30,20,50,0.8);
        }
        
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body { 
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; 
            background: var(--bg-primary); 
            color: var(--text-primary); 
            min-height: 100vh; 
            display: flex; 
            flex-direction: column; 
            transition: background 0.3s, color 0.3s;
        }
        .header { 
            background: var(--bg-secondary); 
            padding: 15px 20px; 
            display: flex; 
            align-items: center; 
            justify-content: space-between; 
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        .header h1 { font-size: 20px; color: var(--accent); }
        .header-actions { display: flex; gap: 10px; align-items: center; }
        .theme-selector { 
            display: flex; 
            gap: 5px; 
            background: var(--bg-tertiary); 
            padding: 5px; 
            border-radius: 20px; 
        }
        .theme-btn { 
            background: transparent; 
            border: none; 
            padding: 8px 12px; 
            border-radius: 15px; 
            cursor: pointer; 
            font-size: 16px;
            transition: all 0.2s;
            opacity: 0.6;
        }
        .theme-btn.active { 
            background: var(--accent); 
            opacity: 1;
            transform: scale(1.1);
        }
        .theme-btn:hover { opacity: 1; }
        .status-badge { 
            background: var(--bg-tertiary); 
            padding: 8px 16px; 
            border-radius: 20px; 
            font-size: 12px; 
        }
        .status-badge.online { background: var(--success); color: #fff; }
        .main-container { 
            flex: 1; 
            display: flex; 
            gap: 20px; 
            padding: 20px; 
            max-width: 1400px; 
            width: 100%; 
            margin: 0 auto; 
        }
        .chat-panel { 
            flex: 1; 
            display: flex; 
            flex-direction: column; 
            background: var(--bg-secondary); 
            border-radius: 16px; 
            overflow: hidden; 
        }
        .log-panel { 
            width: 400px; 
            background: var(--bg-secondary); 
            border-radius: 16px; 
            display: flex; 
            flex-direction: column; 
            overflow: hidden;
        }
        .panel-header { 
            padding: 15px 20px; 
            background: var(--bg-tertiary); 
            font-weight: bold; 
            border-bottom: 1px solid var(--border);
        }
        .messages { flex: 1; overflow-y: auto; padding: 20px; }
        .message { margin-bottom: 20px; animation: fadeIn 0.3s ease; }
        @keyframes fadeIn { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: translateY(0); } }
        .message.user { text-align: right; }
        .message .bubble { 
            display: inline-block; 
            max-width: 80%; 
            padding: 12px 18px; 
            border-radius: 18px; 
            text-align: left; 
            white-space: pre-wrap; 
            word-break: break-word; 
        }
        .message.user .bubble { 
            background: var(--accent); 
            color: #fff; 
            border-bottom-right-radius: 4px; 
        }
        .message.assistant .bubble { 
            background: var(--bg-tertiary); 
            border-bottom-left-radius: 4px; 
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }
        .tool-info { 
            margin-top: 10px; 
            padding: 10px; 
            background: rgba(0,217,255,0.1); 
            border-left: 3px solid var(--accent); 
            border-radius: 4px; 
            font-size: 13px; 
        }
        .tool-info .tool-name { color: var(--accent); font-weight: bold; }
        .tool-info pre { 
            margin-top: 8px; 
            background: var(--code-bg); 
            padding: 10px; 
            border-radius: 4px; 
            overflow-x: auto; 
            font-size: 12px; 
            max-height: 200px; 
        }
        .input-area { 
            padding: 15px; 
            border-top: 1px solid var(--border);
        }
        .input-row { display: flex; gap: 10px; }
        .input-row textarea { 
            flex: 1; 
            background: var(--bg-tertiary); 
            border: 2px solid transparent; 
            border-radius: 12px; 
            padding: 12px 16px; 
            color: var(--text-primary); 
            font-size: 15px; 
            resize: none; 
            max-height: 120px; 
            transition: border-color 0.2s;
        }
        .input-row textarea:focus { 
            outline: none; 
            border-color: var(--accent); 
        }
        .input-row button { 
            background: var(--accent); 
            color: #fff; 
            border: none; 
            padding: 12px 24px; 
            border-radius: 12px; 
            font-size: 16px; 
            font-weight: bold; 
            cursor: pointer; 
            transition: all 0.2s; 
        }
        .input-row button:hover { 
            background: var(--accent-hover); 
            transform: scale(1.02); 
        }
        .input-row button:disabled { 
            background: var(--text-secondary); 
            cursor: not-allowed; 
            transform: none; 
        }
        .loading-dots { display: inline-flex; gap: 4px; }
        .loading-dots span { 
            width: 8px; 
            height: 8px; 
            background: #fff; 
            border-radius: 50%; 
            animation: bounce 1.4s infinite ease-in-out; 
        }
        .loading-dots span:nth-child(1) { animation-delay: -0.32s; }
        .loading-dots span:nth-child(2) { animation-delay: -0.16s; }
        @keyframes bounce { 0%, 80%, 100% { transform: scale(0); } 40% { transform: scale(1); } }
        .quick-actions { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 15px; }
        .quick-btn { 
            background: transparent; 
            border: 1px solid var(--border); 
            color: var(--accent); 
            padding: 8px 16px; 
            border-radius: 20px; 
            font-size: 13px; 
            cursor: pointer; 
            transition: all 0.2s; 
        }
        .quick-btn:hover { 
            background: rgba(0,217,255,0.1); 
            transform: translateY(-2px);
        }
        .log-content { 
            flex: 1; 
            overflow-y: auto; 
            padding: 10px; 
            font-family: 'Courier New', monospace; 
            font-size: 12px; 
        }
        .log-entry { 
            padding: 8px 10px; 
            margin-bottom: 5px; 
            border-radius: 4px; 
            background: var(--bg-tertiary); 
            border-left: 3px solid var(--border);
        }
        .log-entry.info { border-left-color: var(--accent); }
        .log-entry.error { border-left-color: var(--error); background: rgba(255,107,107,0.1); }
        .log-entry.success { border-left-color: var(--success); }
        .log-time { color: var(--text-secondary); font-size: 11px; }
        .log-category { 
            display: inline-block; 
            padding: 2px 6px; 
            border-radius: 3px; 
            font-size: 10px; 
            font-weight: bold; 
            margin-left: 5px;
            background: var(--accent);
            color: #fff;
        }
        .log-message { margin-top: 5px; color: var(--text-primary); }
        .log-data { 
            margin-top: 5px; 
            padding: 5px; 
            background: var(--code-bg); 
            border-radius: 3px; 
            font-size: 11px; 
            overflow-x: auto;
            white-space: pre-wrap;
            word-break: break-all;
        }
        .log-actions { 
            padding: 10px; 
            border-top: 1px solid var(--border); 
            display: flex; 
            gap: 10px; 
        }
        .log-actions button { 
            flex: 1; 
            padding: 8px; 
            border: 1px solid var(--border); 
            background: transparent; 
            color: var(--accent); 
            border-radius: 8px; 
            cursor: pointer; 
            font-size: 12px;
        }
        .log-actions button:hover { background: var(--bg-tertiary); }
        @media (max-width: 1024px) {
            .main-container { flex-direction: column; }
            .log-panel { width: 100%; max-height: 300px; }
        }
    </style>
</head>
<body data-theme="dark">
    <div class="header">
        <h1>🤖 MixClaw Agent</h1>
        <div class="header-actions">
            <div class="theme-selector">
                <button class="theme-btn" onclick="setTheme('light')" title="白天模式">☀️</button>
                <button class="theme-btn active" onclick="setTheme('dark')" title="暗夜模式">🌙</button>
                <button class="theme-btn" onclick="setTheme('purple')" title="紫色模式">💜</button>
            </div>
            <div class="status-badge" id="status-badge">检查中...</div>
        </div>
    </div>
    
    <div class="main-container">
        <div class="chat-panel">
            <div class="panel-header">💬 对话</div>
            <div class="messages" id="messages">
                <div class="message system">
                    <div class="bubble">👋 你好！我是 MixClaw Agent，可以帮你执行代码、运行命令、处理数据。直接输入你的需求即可！</div>
                </div>
            </div>
            <div class="input-area">
                <div class="quick-actions">
                    <button class="quick-btn" onclick="sendQuick('用Python计算斐波那契数列前10项')">🐍 Python计算</button>
                    <button class="quick-btn" onclick="sendQuick('用Node.js获取当前时间')">📦 Node.js</button>
                    <button class="quick-btn" onclick="sendQuick('执行 ls -la 查看文件列表')">💻 Shell命令</button>
                </div>
                <div class="input-row">
                    <textarea id="user-input" placeholder="输入你的问题或需求..." rows="1" onkeydown="handleKeyDown(event)"></textarea>
                    <button id="send-btn" onclick="sendMessage()">发送</button>
                </div>
            </div>
        </div>
        
        <div class="log-panel">
            <div class="panel-header">📋 执行日志</div>
            <div class="log-content" id="log-content">
                <div class="log-entry info">
                    <div class="log-time">系统启动</div>
                    <div class="log-message">等待用户输入...</div>
                </div>
            </div>
            <div class="log-actions">
                <button onclick="clearLogs()">清空日志</button>
                <button onclick="exportLogs()">导出日志</button>
            </div>
        </div>
    </div>

    <script>
        const AGENT_URL = 'http://localhost:8082';
        let isLoading = false;
        let logs = [];
        
        const savedTheme = localStorage.getItem('theme') || 'dark';
        document.body.setAttribute('data-theme', savedTheme);

        function setTheme(theme) {
            document.body.setAttribute('data-theme', theme);
            localStorage.setItem('theme', theme);
            
            document.querySelectorAll('.theme-btn').forEach(btn => {
                btn.classList.remove('active');
            });
            event.target.classList.add('active');
        }

        document.addEventListener('DOMContentLoaded', function() {
            const savedTheme = localStorage.getItem('theme') || 'dark';
            document.body.setAttribute('data-theme', savedTheme);
            
            document.querySelectorAll('.theme-btn').forEach(btn => {
                btn.classList.remove('active');
                if (btn.getAttribute('title').includes(savedTheme === 'light' ? '白天' : savedTheme === 'purple' ? '紫色' : '暗夜')) {
                    btn.classList.add('active');
                }
            });
        });

        function addLog(category, message, data, type = 'info') {
            const now = new Date();
            const timeStr = now.toLocaleTimeString('zh-CN', { hour12: false });
            
            const logEntry = {
                time: timeStr,
                category: category,
                message: message,
                data: data,
                type: type
            };
            
            logs.push(logEntry);
            
            const logContent = document.getElementById('log-content');
            const entryDiv = document.createElement('div');
            entryDiv.className = 'log-entry ' + type;
            
            let html = '<div class="log-time">' + timeStr + '</div>';
            html += '<span class="log-category">' + category + '</span>';
            html += '<div class="log-message">' + message + '</div>';
            
            if (data) {
                const dataStr = typeof data === 'string' ? data : JSON.stringify(data, null, 2);
                html += '<div class="log-data">' + escapeHtml(dataStr.substring(0, 500)) + (dataStr.length > 500 ? '...' : '') + '</div>';
            }
            
            entryDiv.innerHTML = html;
            logContent.appendChild(entryDiv);
            logContent.scrollTop = logContent.scrollHeight;
        }

        function clearLogs() {
            logs = [];
            document.getElementById('log-content').innerHTML = '<div class="log-entry info"><div class="log-time">日志已清空</div><div class="log-message">等待新的操作...</div></div>';
        }

        function exportLogs() {
            const logText = logs.map(log => {
                let line = '[' + log.time + '] [' + log.category + '] ' + log.message;
                if (log.data) {
                    line += '\\n' + (typeof log.data === 'string' ? log.data : JSON.stringify(log.data, null, 2));
                }
                return line;
            }).join('\\n\\n');
            
            const blob = new Blob([logText], { type: 'text/plain' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = 'agent-logs-' + new Date().toISOString().slice(0,10) + '.txt';
            a.click();
            URL.revokeObjectURL(url);
        }

        async function checkHealth() {
            try {
                const res = await fetch(AGENT_URL + '/health');
                const data = await res.json();
                const badge = document.getElementById('status-badge');
                if (data.success) {
                    badge.textContent = '✅ 在线';
                    badge.className = 'status-badge online';
                } else {
                    badge.textContent = '❌ 离线';
                }
            } catch (e) {
                document.getElementById('status-badge').textContent = '❌ 离线';
            }
        }

        function addMessage(role, content, toolInfo) {
            const messages = document.getElementById('messages');
            const msg = document.createElement('div');
            msg.className = 'message ' + role;
            
            let html = '<div class="bubble">' + escapeHtml(content) + '</div>';
            
            if (toolInfo) {
                html += '<div class="tool-info">';
                html += '<div class="tool-name">🔧 ' + toolInfo.name + '</div>';
                if (toolInfo.input) {
                    html += '<pre>' + escapeHtml(toolInfo.input) + '</pre>';
                }
                if (toolInfo.output) {
                    html += '<pre>输出:\n' + escapeHtml(toolInfo.output.substring(0, 500)) + (toolInfo.output.length > 500 ? '...' : '') + '</pre>';
                }
                html += '</div>';
            }
            
            msg.innerHTML = html;
            messages.appendChild(msg);
            messages.scrollTop = messages.scrollHeight;
        }

        function escapeHtml(text) {
            if (!text) return '';
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }

        function setLoading(loading) {
            isLoading = loading;
            const btn = document.getElementById('send-btn');
            const input = document.getElementById('user-input');
            
            if (loading) {
                btn.disabled = true;
                btn.innerHTML = '<span class="loading-dots"><span></span><span></span><span></span></span>';
                input.disabled = true;
            } else {
                btn.disabled = false;
                btn.textContent = '发送';
                input.disabled = false;
                input.focus();
            }
        }

        async function sendMessage() {
            if (isLoading) return;
            
            const input = document.getElementById('user-input');
            const message = input.value.trim();
            if (!message) return;
            
            input.value = '';
            addMessage('user', message);
            addLog('USER_INPUT', '用户输入: ' + message, null, 'info');
            setLoading(true);
            
            addLog('LLM_REQUEST', '发送请求到 Agent...', { message: message }, 'info');
            
            try {
                const res = await fetch(AGENT_URL + '/agent/chat', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ message })
                });
                
                const data = await res.json();
                
                if (data.success && data.data) {
                    const result = data.data;
                    
                    if (result.tool_used) {
                        addLog('TOOL_CALL', '调用工具: ' + result.tool_used, result.tool_input, 'info');
                        addLog('TOOL_EXEC', '工具执行完成', { output: result.tool_output }, 'success');
                    }
                    
                    const toolInfo = result.tool_used ? {
                        name: result.tool_used,
                        input: result.tool_input,
                        output: result.tool_output
                    } : null;
                    
                    addMessage('assistant', result.response || result.error || '完成', toolInfo);
                    addLog('LLM_RESPONSE', '收到响应', { response: result.response }, 'success');
                } else {
                    addMessage('assistant', data.error || '请求失败', null);
                    addLog('ERROR', '请求失败', data.error, 'error');
                }
            } catch (e) {
                addMessage('assistant', '网络错误: ' + e.message, null);
                addLog('ERROR', '网络错误', e.message, 'error');
            }
            
            setLoading(false);
        }

        function sendQuick(text) {
            document.getElementById('user-input').value = text;
            sendMessage();
        }

        function handleKeyDown(e) {
            if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                sendMessage();
            }
        }

        document.getElementById('user-input').addEventListener('input', function() {
            this.style.height = 'auto';
            this.style.height = Math.min(this.scrollHeight, 120) + 'px';
        });

        checkHealth();
        setInterval(checkHealth, 30000);
    </script>
</body>
</html>`

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("[UI] UI 服务启动...")

	port := 3000
	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &port)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/health", handleHealth)

	log.Printf("[UI] HTTP 服务启动在端口 %d", port)
	log.Printf("[UI] 访问地址: http://localhost:%d", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"service": "ui",
		"time":    time.Now().Format(time.RFC3339),
	})
}
