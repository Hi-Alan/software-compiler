package main

import (
	"io"
	"net/http"
	"strings"
)

// handleLogout is a real sign-out: it expires the session and CSRF cookies on
// the server, so clearing sessionStorage alone can no longer leave a usable
// session behind.
func (s *server) handleLogout(w http.ResponseWriter, r *http.Request) {
	for _, cookie := range []*http.Cookie{
		{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode},
		{Name: csrfCookie, Value: "", Path: "/", MaxAge: -1, SameSite: http.SameSiteStrictMode},
	} {
		http.SetCookie(w, cookie)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	token := r.URL.Query().Get("token")
	if token != "" {
		if !constantTimeEqual(token, s.token) {
			// A browser gets the form again, with the reason it was rejected;
			// only non-browser callers see the JSON error.
			if !wantsHTML(r) {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized", "message": "invalid login token"})
				return
			}
			writeLoginPage(w, http.StatusUnauthorized, s.csrfToken, "invalid_token")
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: sessionCookie, Value: s.token, Path: "/", HttpOnly: true,
			SameSite: http.SameSiteStrictMode, Secure: false,
		})
	}
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: s.csrfToken, Path: "/",
		SameSite: http.SameSiteStrictMode, Secure: false,
	})
	writeLoginPage(w, http.StatusOK, s.csrfToken, "")
}

func (s *server) handleLoginScript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = io.WriteString(w, loginJS)
}

func wantsHTML(r *http.Request) bool {
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html")
}

// writeLoginPage renders the login shell. state carries a reason code the page
// script turns into a localized message; it is never interpolated as markup.
func writeLoginPage(w http.ResponseWriter, status int, csrf, state string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-CSRF-Token", csrf)
	w.Header().Set("X-CSRF-Header", csrfHeader)
	w.WriteHeader(status)
	_, _ = io.WriteString(w, strings.Replace(loginHTML, "{{state}}", state, 1))
}

const loginHTML = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>BM Editor</title><meta name="csrf-token" content="">
<style>body{font:15px/1.5 system-ui,sans-serif;margin:0;display:grid;place-items:center;min-height:100vh;background:#f5f7fb;color:#182230}main{width:min(28rem,calc(100vw - 2rem));padding:2rem;background:white;border:1px solid #dce3ee;border-radius:14px;box-shadow:0 12px 40px #18223012}input{font:inherit;width:100%;box-sizing:border-box;padding:.65rem;border:1px solid #b8c4d4;border-radius:8px}button{font:inherit;margin-top:1rem;padding:.65rem 1rem;border:0;border-radius:8px;background:#2458d6;color:white;cursor:pointer}.hint{color:#5b687a;font-size:.9rem}.error{margin:0 0 1rem;padding:.6rem .75rem;border:1px solid #e7b4b4;border-radius:8px;background:#fdf0f0;color:#9b2c2c;font-size:.9rem}.error[hidden]{display:none}</style>
<script src="/login.js" defer></script></head><body><main data-login-state="{{state}}"><h1>BM Editor</h1><p id="error" class="error" hidden></p><p id="message" class="hint">Checking login…</p><label for="token" id="token-label">Startup token</label><input id="token" type="password" autocomplete="off" spellcheck="false"><button id="save" type="button">Open editor</button><p class="hint" id="hint">The token is kept in this tab's sessionStorage and sent with every API request.</p></main></body></html>`

const loginJS = `(function(){
  var zh = String(navigator.language || '').toLowerCase().indexOf('zh') === 0;
  var copy = zh ? {
    title: 'BM Editor 登录',
    checking: '正在检查登录状态…',
    empty: '请输入 bm-editor 启动时打印的 token。',
    saved: '登录成功，正在打开编辑器…',
    signedIn: '已登录，正在打开编辑器…',
    label: '启动 token',
    submit: '打开编辑器',
    hint: 'token 保存在本标签页的 sessionStorage，并随每个 API 请求发送。',
    error: 'token 不正确，请使用 bm-editor 启动时打印的值。'
  } : {
    title: 'BM Editor',
    checking: 'Checking login…',
    empty: 'Enter the startup token printed by bm-editor.',
    saved: 'Login saved. Opening editor…',
    signedIn: 'Already signed in. Opening editor…',
    label: 'Startup token',
    submit: 'Open editor',
    hint: 'The token is kept in this tab sessionStorage and sent with every API request.',
    error: 'That token is not valid. Use the value printed by bm-editor at startup.'
  };
  document.documentElement.lang = zh ? 'zh-CN' : 'en';
  document.title = copy.title;
  var params = new URLSearchParams(window.location.search);
  var input = document.getElementById('token');
  var message = document.getElementById('message');
  var button = document.getElementById('save');
  var errorBox = document.getElementById('error');
  var main = document.querySelector('main');
  var state = main ? main.getAttribute('data-login-state') || '' : '';
  if(state === 'invalid_token' && errorBox){ errorBox.textContent = copy.error; errorBox.hidden = false; }
  var label = document.getElementById('token-label');
  var hint = document.getElementById('hint');
  if(label) label.textContent = copy.label;
  if(button) button.textContent = copy.submit;
  if(hint) hint.textContent = copy.hint;
  function store(value){
    var token = String(value || '').trim();
    if(!token){ message.textContent = copy.empty; return false; }
    sessionStorage.setItem('bm-editor-token', token);
    sessionStorage.setItem('bmEditorToken', token);
    return true;
  }
  function openEditor(){
    if(!store(input ? input.value : '')) return;
    window.location.replace('/');
  }
  var queryToken = params.get('token');
  if(state === 'invalid_token'){
    // The server already rejected this token. Storing it would send a known bad
    // credential with every request, so the form stays open with the reason.
    // The error line above already explains the rejection; keep the status
    // line out of the way instead of repeating the same sentence.
    if(message) message.hidden = true;
    if(input) input.focus();
  } else if(queryToken){
    params.delete('token');
    var cleaned = window.location.pathname + (params.toString() ? '?' + params.toString() : '') + window.location.hash;
    window.history.replaceState(window.history.state, '', cleaned);
    if(store(queryToken)){
      message.textContent = copy.saved;
      window.location.replace('/');
    }
  } else if(sessionStorage.getItem('bm-editor-token') || sessionStorage.getItem('bmEditorToken')){
    message.textContent = copy.signedIn;
    window.location.replace('/');
  } else {
    message.textContent = copy.empty;
  }
  if(button) button.addEventListener('click', openEditor);
  if(input) input.addEventListener('keydown', function(event){ if(event.key === 'Enter') openEditor(); });
})();
`
