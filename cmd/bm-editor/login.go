package main

import (
	"io"
	"net/http"
)

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	token := r.URL.Query().Get("token")
	if token != "" {
		if !constantTimeEqual(token, s.token) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized", "message": "invalid login token"})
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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-CSRF-Token", s.csrfToken)
	w.Header().Set("X-CSRF-Header", csrfHeader)
	_, _ = io.WriteString(w, loginHTML)
}

func (s *server) handleLoginScript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = io.WriteString(w, loginJS)
}

const loginHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>BM Editor login</title><meta name="csrf-token" content="">
<style>body{font:15px/1.5 system-ui,sans-serif;margin:0;display:grid;place-items:center;min-height:100vh;background:#f5f7fb;color:#182230}main{width:min(28rem,calc(100vw - 2rem));padding:2rem;background:white;border:1px solid #dce3ee;border-radius:14px;box-shadow:0 12px 40px #18223012}input{font:inherit;width:100%;box-sizing:border-box;padding:.65rem;border:1px solid #b8c4d4;border-radius:8px}button{font:inherit;margin-top:1rem;padding:.65rem 1rem;border:0;border-radius:8px;background:#2458d6;color:white;cursor:pointer}.hint{color:#5b687a;font-size:.9rem}</style>
<script src="/login.js" defer></script></head><body><main><h1>BM Editor</h1><p id="message" class="hint">Checking login…</p><label for="token">Startup token</label><input id="token" type="password" autocomplete="off" spellcheck="false"><button id="save" type="button">Open editor</button><p class="hint">The token is kept in this tab's sessionStorage and sent with every API request.</p></main></body></html>`

const loginJS = `(function(){
  var params = new URLSearchParams(window.location.search);
  var input = document.getElementById('token');
  var message = document.getElementById('message');
  var button = document.getElementById('save');
  function store(value){
    var token = String(value || '').trim();
    if(!token){ message.textContent = 'Enter the startup token printed by bm-editor.'; return false; }
    sessionStorage.setItem('bm-editor-token', token);
    sessionStorage.setItem('bmEditorToken', token);
    return true;
  }
  function openEditor(){
    if(!store(input ? input.value : '')) return;
    if(window.location.pathname === '/login'){
      window.location.replace('/');
    } else {
      window.location.replace('/');
    }
  }
  var queryToken = params.get('token');
  if(queryToken){
    params.delete('token');
    var cleaned = window.location.pathname + (params.toString() ? '?' + params.toString() : '') + window.location.hash;
    window.history.replaceState(window.history.state, '', cleaned);
    if(store(queryToken)){
      message.textContent = 'Login saved. Opening editor…';
      window.location.replace('/');
    }
  } else if(sessionStorage.getItem('bm-editor-token') || sessionStorage.getItem('bmEditorToken')){
    message.textContent = 'Already signed in. Opening editor…';
    window.location.replace('/');
  } else {
    message.textContent = 'Enter the startup token printed by bm-editor.';
  }
  if(button) button.addEventListener('click', openEditor);
  if(input) input.addEventListener('keydown', function(event){ if(event.key === 'Enter') openEditor(); });
})();
`
