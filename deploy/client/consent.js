const token = location.hash.slice(1) || sessionStorage.getItem('panel') || '';
if (token) sessionStorage.setItem('panel',token);
history.replaceState(null,'',location.pathname+location.search);
const byId = id => document.getElementById(id);
const check = byId('agree'), proceed = byId('continue'), decline = byId('decline');
check.checked = false;
check.onchange = () => { proceed.disabled = !check.checked; };
async function decide(accept) {
  if (accept && !check.checked) return;
  check.disabled = proceed.disabled = decline.disabled = true;
  byId('error').textContent = '';
  try {
    const response = await fetch('/consent', {
      method:'POST', headers:{'Content-Type':'application/json','X-Panel':token},
      body:JSON.stringify({Version:policyVersion,Accept:accept})
    });
    if (response.status === 409) { location.reload(); return; }
    if (!response.ok) throw new Error();
    if (accept) { location.reload(); return; }
    byId('policy').hidden = true;
    byId('closed').hidden = false;
    byId('language').hidden = true;
  } catch {
    byId('error').textContent = tr('処理できませんでした。設定フォルダーの書き込み権限を確認し、アプリから管理画面を開き直してください。');
    check.disabled = decline.disabled = false;
    proceed.disabled = !check.checked;
  }
}
proceed.onclick = () => decide(true);
decline.onclick = () => decide(false);
