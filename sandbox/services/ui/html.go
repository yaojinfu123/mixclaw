package ui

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
        
        [data-theme="sepia"] {
            --bg-primary: linear-gradient(135deg, #f4ecd8 0%, #e6d5b8 100%);
            --bg-secondary: rgba(244,236,216,0.9);
            --bg-tertiary: #fff9e6;
            --text-primary: #5b4636;
            --text-secondary: #8b7355;
            --accent: #8b4513;
            --accent-hover: #a0522d;
            --border: rgba(139,69,19,0.3);
            --success: #558b2f;
            --error: #c62828;
            --code-bg: #faf0e6;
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
        .chat-container { 
            flex: 1; 
            max-width: 900px; 
            width: 100%; 
            margin: 0 auto; 
            display: flex; 
            flex-direction: column; 
            padding: 20px; 
        }
        .messages { flex: 1; overflow-y: auto; padding: 20px 0; }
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
            background: var(--bg-secondary); 
            border-radius: 16px; 
            padding: 15px; 
            margin-top: 20px; 
            box-shadow: 0 4px 15px rgba(0,0,0,0.1);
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
                <button class="theme-btn" onclick="setTheme('sepia')" title="护眼模式">📖</button>
            </div>
            <div class="status-badge" id="status-badge">检查中...</div>
        </div>
    </div>
    
    <div class="chat-container">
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

    <script>
        const AGENT_URL = 'http://localhost:8081';
        let isLoading = false;
        
        const savedTheme = localStorage.getItem('theme') || 'dark';
        setTheme(savedTheme);

        function setTheme(theme) {
            document.body.setAttribute('data-theme', theme);
            localStorage.setItem('theme', theme);
            
            document.querySelectorAll('.theme-btn').forEach(btn => {
                btn.classList.remove('active');
            });
            event?.target?.classList.add('active');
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
            setLoading(true);
            
            try {
                const res = await fetch(AGENT_URL + '/agent/chat', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ message })
                });
                
                const data = await res.json();
                
                if (data.success && data.data) {
                    const result = data.data;
                    const toolInfo = result.tool_used ? {
                        name: result.tool_used,
                        input: result.tool_input,
                        output: result.tool_output
                    } : null;
                    
                    addMessage('assistant', result.response || result.error || '完成', toolInfo);
                } else {
                    addMessage('assistant', data.error || '请求失败', null);
                }
            } catch (e) {
                addMessage('assistant', '网络错误: ' + e.message, null);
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
