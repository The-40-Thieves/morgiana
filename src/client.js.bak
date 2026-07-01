document.addEventListener('DOMContentLoaded', function() {
  document.body.addEventListener('htmx:afterRequest', function() {
    var el = document.getElementById('last-updated-time');
    if (el) el.textContent = 'Last Updated: ' + new Date().toLocaleString('en-US', {month:'short',day:'numeric',hour:'2-digit',minute:'2-digit',second:'2-digit',hour12:false});
  });
  var tabs = document.querySelectorAll('.console-tabs .tab-btn');
  tabs.forEach(function(btn) {
    btn.addEventListener('click', function() {
      var tab = btn.getAttribute('data-tab');
      if (!tab) return;
      tabs.forEach(function(b) { b.classList.remove('active'); });
      document.querySelectorAll('.tab-content').forEach(function(c) { c.classList.remove('active'); c.style.display='none'; });
      btn.classList.add('active');
      var ac = document.getElementById('tab-content-'+tab);
      if (ac) { ac.classList.add('active'); ac.style.display='flex'; }
    });
  });
  ['agy','hermes'].forEach(function(tab) {
    var inp = document.getElementById('input-'+tab);
    var btn = document.getElementById('btn-'+tab);
    if (!inp || !btn) return;
    btn.addEventListener('click', function() { sendMsg(tab); });
    inp.addEventListener('keydown', function(e) { if (e.key==='Enter' && !e.shiftKey) { e.preventDefault(); sendMsg(tab); } });
  });
});

function processBuffer(buf, respEl, thinkEl, inpEl, btnEl) {
  var parts = buf.split('\n\n');
  var leftover = parts.pop();
  parts.forEach(function(event) {
    if (!event.trim()) return;
    var data = []; var done = false;
    event.split('\n').forEach(function(line) {
      if (line.startsWith('data: ')) {
        var d = line.slice(6);
        if (d === '[DONE]') done = true; else data.push(d);
      }
    });
    if (data.length && respEl) { respEl.textContent += data.join('\n'); respEl.scrollTop = respEl.scrollHeight; }
    if (done) { if(inpEl) inpEl.disabled=false; if(btnEl) btnEl.disabled=false; if(thinkEl) thinkEl.style.display='none'; }
  });
  return leftover;
}

async function sendMsg(tab) {
  var inp = document.getElementById('input-'+tab);
  var btn = document.getElementById('btn-'+tab);
  var resp = document.getElementById('response-'+tab);
  var think = document.getElementById('thinking-'+tab);
  if (!inp||!btn||!resp||!think) return;
  var msg = inp.value.trim();
  if (!msg) return;
  resp.textContent += (resp.textContent ? '\n\n' : '') + '> ' + msg + '\n\n';
  inp.value=''; inp.disabled=true; btn.disabled=true; think.style.display='flex';
  resp.scrollTop = resp.scrollHeight;
  try {
    var res = await fetch('/api/chat/'+tab, {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({message:msg})});
    if (!res.ok) { resp.textContent += 'Error: '+res.statusText+'\n'; return; }
    var reader = res.body.getReader();
    var dec = new TextDecoder('utf-8');
    var buf = '';
    while (true) {
      var chunk = await reader.read();
      if (chunk.done) { if (buf) processBuffer(buf,resp,think,inp,btn); break; }
      buf += dec.decode(chunk.value,{stream:true});
      buf = processBuffer(buf,resp,think,inp,btn);
    }
  } catch(e) { resp.textContent += '\nError: '+e.message+'\n'; }
  finally { think.style.display='none'; inp.disabled=false; btn.disabled=false; }
}
