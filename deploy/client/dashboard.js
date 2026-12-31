const onLinux=document.documentElement.dataset.platform==='LINUX';
let showSettings = location.search === "?settings";
const el = id => document.getElementById(id);
const token = location.hash.slice(1) || sessionStorage.getItem('panel') || '';
history.replaceState(null, '', '/');
if (token) sessionStorage.setItem('panel', token);
const headers = {'X-Panel': token};
let previous = '', exiting = false, pending = false;
const numbers = ['FPS','Mbps'];
const options = ['AutoStart','AutoShare','OpenDashboard','Online'];
const fields = [...numbers,'Encoding','AuthMode','UserID','BrowserMode'];

function startURL(){
  return el('startMode').value==='template'?'template':el('startMode').value==='custom'?el('StartURL').value.trim():'';
}
const profiles = Array.from(el('profiles').children);
let credentialReady=false, saved, activeSettings, presets, warning='', dirty=false, saving=false;
function allowLanguageChange(){return !dirty||confirm(tr('未保存の変更を破棄して言語を切り替えますか？'))}
const same = (a,b) => [...fields,...options,'Audio'].every(k=>a[k]===b[k])&&(a.StartURL||'')===(b.StartURL||'');
const describe = s => [s.FPS+' FPS',s.Mbps+' Mbps',
  s.Encoding==='cpu'?'CPU':tr('自動'),
  s.BrowserMode==='fullscreen'?tr('通常の全画面（F11）'):tr('キオスク（標準）'),s.Audio?tr('音声オン'):tr('音声オフ'),s.AuthMode==='tailscale'?tr('Tailscaleのみ'):'ID '+s.UserID,!s.Online||!s.StartURL?tr('時計'):s.StartURL==='template'?tr('テンプレート'):tr('指定URL'),
  s.AutoStart?tr('自動開始'):tr('手動開始'),s.OpenDashboard?tr('管理画面を開く'):tr('管理画面を開かない'),
  s.Online?tr('外部通信オン'):tr('外部通信オフ'),s.AutoShare?tr('自動共有'):tr('手動共有')].join(' · ');
function readSettings(){
  const values={Width:saved.Width,Height:saved.Height,Scale:saved.Scale};
  for(const k of numbers) values[k]=Number(el(k).value);
  values.BrowserMode=el('BrowserMode').value;
  values.Codec='auto';
  values.Encoding=el('Encoding').value;
  values.Audio=saved?.Audio??true;
  values.AuthMode=el('AuthMode').value;
  values.UserID=values.AuthMode==='tailscale' ? saved.UserID : el('UserID').value;
  values.StartURL=startURL();
  for(const k of options) values[k]=el(k).checked;
  return values;
}
function fill(s){
  for(const k of options) el(k).checked=s[k];
  el('startMode').value=!s.StartURL?'clock':s.StartURL==='template'?'template':'custom';
  el('StartURL').value=el('startMode').value==='custom'?s.StartURL:'';
  for(const k of fields) el(k).value=s[k];
}
function tab(settings){
  el('settings').hidden=!settings;
  el('home').hidden=settings;
  el('settingsTab').setAttribute('aria-pressed', String(settings));
  el('homeTab').setAttribute('aria-pressed', String(!settings));
}
function note(message,warn=false){
  el('saveNote').textContent=message;
  el('saveNote').classList.toggle('warn',warn);
}
function updateSettings(){
  const custom=el('startMode').value==='custom';
  el('startCustom').hidden=!custom;
  el('StartURL').disabled=!custom;
  el('StartURL').required=custom;
  const draft=readSettings();
  const tail=draft.AuthMode==='tailscale';
  el('idLabel').hidden=tail;
  el('UserID').disabled=tail;
  el('authHelp').hidden=tail;
  el('risk').hidden=!tail;
  const skip=saved.AuthMode==='tailscale';
  const keep=!skip && draft.UserID===saved.UserID && credentialReady;
  for(const k of ['password','repeat']){
    el(k).disabled=tail;
    if(tail)el(k).value='';
    el(k).required=!tail && (!keep || !!el('password').value || !!el('repeat').value);
  }
  el('credentialHint').textContent=keep?tr('設定済みです。変更しない場合は両方とも空欄にしてください。'):tr('空白を除く半角英数字・記号を12〜128文字で入力してください。');
  el('authSummary').textContent=skip?tr('配信用パスワードの入力は不要です。'):credentialReady?tr('設定済みのIDとパスワードで接続します。'):tr('配信設定でパスワードを設定してください。');
  const current=activeSettings||saved;
  const remote=current.AuthMode==='tailscale';
  el('localLink').href='http://127.0.0.1:18770/play/';
  el('localLogin').textContent=remote?tr('この管理画面からパスワード入力なしで開けます。'):tr('ユーザーIDは ')+current.UserID+tr(' です。保存したパスワードを使います。');
  el('remoteLogin').textContent=remote?tr('配信用IDとパスワードは不要です。'):tr('ユーザーIDは ')+current.UserID+tr(' です。QRコードにパスワードは含まれません。');
  el('scope').hidden=!remote;
  el('scope').textContent=tr('Tailscaleのみで認証します。許可されたすべての端末が追加のパスワードなしで操作できます。');
  dirty=!!el('password').value||!!el('repeat').value||!same(draft,saved)||(custom&&!draft.StartURL);
  const next=activeSettings && !same(activeSettings,saved);
  const hint=warning || (dirty?tr('未保存の変更があります。配信設定で保存してください。'):
    next?tr('次回の配信開始時に保存済みの設定を反映します。'):'');
  el('savedHint').textContent=hint;
  el('savedHint').classList.toggle('warn',!!warning||dirty);
  el('summary').textContent=describe(saved);
  el('current').textContent=activeSettings?tr('今回の起動設定　')+describe(activeSettings):tr('配信を開始すると、保存済みの設定が適用されます。');
  el('saved').textContent=tr('保存済み　')+describe(saved);
  profiles.forEach((button,i)=>button.setAttribute('aria-pressed',
    String(numbers.every(k=>draft[k]===presets[i][k]))));
  el('save').disabled=saving||(!dirty&&!warning);
  el('form').querySelector('button').disabled=dirty||saving||(!skip&&!credentialReady);
  note(hint||tr('設定はこのPCのユーザー別フォルダーに保存します。配信用パスワードは保存しません。'),!!warning||dirty);
}
function syncSettings(data){
  const visible=['setup','local','waiting','shared','error'].includes(data.State) && !!data.Saved;
  el('tabs').hidden=!visible;
  if(!visible){tab(false);return}
  if(showSettings){tab(true);showSettings=false}
  if(!saved||(!dirty&&!saving&&!same(saved,data.Saved))) fill(data.Saved);
  credentialReady=data.CredentialReady;
  saved=data.Saved;
  activeSettings=data.Active;
  presets=data.Presets;
  warning=tr(data.Warning);
  updateSettings();
}
el('settingsTab').onclick=()=>tab(true);
el('homeTab').onclick=()=>tab(false);
profiles.forEach((button,i)=>button.onclick=()=>{
  for(const k of numbers) el(k).value=presets[i][k];
  updateSettings();
});
el('reset').onclick=()=>{for(const k of fields)if(!['AuthMode','UserID','BrowserMode'].includes(k))el(k).value=presets[1][k];updateSettings()};
el('settings').oninput=e=>{

  updateSettings();
};
el('settings').addEventListener('invalid',()=>el('advanced').open=true,true);
el('settings').onsubmit=async e=>{
  e.preventDefault();
  if(saving)return;
  const values=readSettings();
  const Password=el('password').value,Repeat=el('repeat').value;
  if(Password!==Repeat){note(tr('パスワードが一致しません。'),true);return}
  if(Password&&!/^[!-~]{12,128}$/.test(Password)){note(tr('空白を除く半角英数字・記号を12〜128文字で入力してください。'),true);return}
  const EndSession=!!activeSettings && (!!Password || activeSettings.AuthMode!==values.AuthMode || activeSettings.UserID!==values.UserID);
  if(EndSession&&!confirm(tr('認証の変更を保存し、配信と共有を停止してアプリを終了しますか？')))return;
  if(values.AutoShare && (!saved.AutoShare || saved.AuthMode!==values.AuthMode) &&
    !confirm(tr('次回から配信開始時に自動共有します。アクセス範囲と証明書の公開記録について確認しましたか？')))return;
  if(values.StartURL&&el('startMode').value!=='template'){
    try{
      const u=new URL(values.StartURL);
      if(!/^https?:\/\/[^/?#]/i.test(values.StartURL)||/[\x00-\x20\x7f\\]/.test(values.StartURL)||u.username||u.password||u.href.length>4096)throw Error();
      values.StartURL=u.href;
      if(el('startMode').value==='custom')el('StartURL').value=u.href;
    }catch{note(tr('認証情報を含まないHTTP・HTTPSの起動URLを入力してください。'),true);return}
  }
  saving=true;
  updateSettings();
  try{
    const r=await fetch('/configure',{method:'POST',headers:{...headers,'Content-Type':'application/json'},body:JSON.stringify({Settings:values,Password,Repeat,EndSession})});
    if(!r.ok)throw Error();
    el('password').value=el('repeat').value='';
    if(r.status===202){exiting=true;sessionStorage.removeItem('panel');return}
    saved=values;
    warning='';
    previous='';
    await refresh();
    if(!dirty)note(activeSettings?tr('保存しました。現在の配信はそのままで、次回の起動時に反映します。'):tr('保存しました。「接続管理」から配信を開始できます。'));
  }catch{note(tr('保存できませんでした。入力内容と保存先を確認してください。'),true)}
  finally{
    saving=false;
    const text=el('saveNote').textContent,warn=el('saveNote').classList.contains('warn');
    updateSettings();
    note(text,warn);
  }
};

function renderPC(report,state){
  const ready=state==='setup';
  el('pc').hidden=!report || (!ready && state!=='preflight');
  if(el('pc').hidden)return;
  el('pc').classList.toggle('compact',ready);
  el('pcStep').hidden=ready;
  el('pcTitle').textContent=tr(report.Title);
  el('pcGuide').textContent=tr(report.Guide);
  el('pcShell').hidden=!report.Command;
  el('pcCommand').value=report.Command;
  el('pcCopy').textContent=tr('コピー');
  const provision=el('pcProvision');
  provision.hidden=!report.Step;
  provision.textContent=report.Step==='software'?tr('今回はソフトウェア描画で続ける'):report.Step==='installWSL'?tr('同意して WSL を導入'):tr('同意して専用 Ubuntu を作成');
  provision.onclick=()=>{if(report.Step)act(report.Step,'',true)};
  el('pcContinue').hidden=!!report.Packages;
  el('pcRetry').hidden=!ready && !report.Packages;
  el('pcSoftware').hidden=!report.Packages;
  el('pcPackages').textContent=tr(report.Packages);
  if(el('pcDetails').dataset.state!==state){
    el('pcDetails').open=!ready;
    el('pcDetails').dataset.state=state;
  }
  const warnings=report.Checks.filter(row=>!row.OK).length;
  el('pcSummary').textContent=tr('PC 自動診断　')+(ready?tr('配信準備完了'):tr('診断結果'))+(warnings?tr(' ・ 要確認 ')+warnings+tr('件'):'');
  el('pcChecks').replaceChildren(...report.Checks.map(row=>{
    const line=document.createElement('p'), label=document.createElement('strong');
    label.textContent=(row.OK?'✓ ':'△ ')+tr(row.Label);
    if(!row.OK)label.className='warn';
    line.append(label,document.createTextNode(tr(row.Detail)));
    return line;
  }));
}
for(const prefix of ['pc','linux'])el(prefix+'Copy').onclick=async()=>{
  const field=el(prefix+'Command');
  try{await navigator.clipboard.writeText(field.value);el(prefix+'Copy').textContent=tr('コピーしました')}
  catch{field.select();el(prefix+'Copy').textContent=tr('Ctrl+C でコピー')}
};
el('pcContinue').onclick=el('pcRetry').onclick=()=>act('recheckPC');
el('pcInstall').onclick=()=>act('install','',true);

function render(data) {
  const {State:s, Message:message, URL:url, QR:qr} = data;
  const msg=tr(message);
  if (previous === JSON.stringify(data)) return;
  previous = JSON.stringify(data);
  syncSettings(data);
  renderPC(data.PC,s);
  const active = ['local','waiting','shared'].includes(s);
  el('state').textContent = ({preflight:tr('セットアップ'),install:tr('初回準備'),setup:tr('準備完了'),busy:tr('準備中'),local:data.Dedicated?tr('専用経路で運用'):tr('PC内のみ'),
    waiting:tr('共有を確認中'),shared:tr('HTTPS 共有中'),error:tr('要確認'),closed:tr('終了'),offline:tr('接続なし'),closing:tr('終了中')})[s];
  el('state').classList.toggle('on',active);
  el('message').hidden = active || s==='setup' || s==='install' || s==='preflight';
  el('title').textContent = ({busy:tr('準備しています'),error:tr('起動を確認してください'),closed:tr('終了しました'),
    offline:tr('管理画面に接続できません'),closing:tr('終了しています')})[s] || '';
  el('detail').textContent = msg;
  el('install').hidden = s!=='install';
  el('packages').textContent = s==='install' ? msg : '';
  el('setup').hidden = s!=='setup';
  el('running').hidden = !active;
  el('notice').textContent = active ? msg : '';
  localShare=s==='local' && !data.Dedicated;
  updateHTTPS();
  el('diagnosis').hidden = !['install','setup','local','shared','error'].includes(s);
  el('tsSteps').hidden=(!data.PC&&!onLinux)||!!data.Dedicated || !['setup','local'].includes(s);
  el('tsInstall').disabled=!!data.TS?.Busy;
  el('tsResult').textContent=tr(data.TS?.Message)||'';
  if(!el('diagnosis').hidden) diagnose();
  el('pair').hidden = !['waiting','shared'].includes(s);
  el('agree').checked = false;
  el('share').disabled = true;
  el('placeholder').hidden = !!qr;
  el('placeholder').textContent = url ? tr('URLをコピーしてください') : tr('接続先を確認中');
  el('qr').hidden = !qr;
  if(qr) el('qr').src = qr; else el('qr').removeAttribute('src');
  el('url').value = url ? url+'play/' : '';
  el('copy').disabled = !url;
  el('feedback').textContent = '';
  el('end').hidden = s==='closed';
  el('close').disabled = ['busy','offline','closing'].includes(s);
}
async function refresh() {
  try {
    const response = await fetch('/status',{headers,cache:'no-store',signal:AbortSignal.timeout(4000)});
    if(!response.ok) throw Error();
    render(await response.json());
  } catch {
    render(exiting ? {State:'closed',Message:tr('このタブを閉じてください。')} :
      {State:'offline',Message:tr('起動時に自動で開いたタブを使ってください。')});
  }
}
async function act(Op, Password='', Consent=false) {
  if (pending) return;
  pending=true;
  el('error').textContent='';
  try {
    const r=await fetch('/action',{method:'POST',headers:{...headers,'Content-Type':'application/json'},
      body:JSON.stringify({Op,Password,Consent})});
    if(!r.ok) throw Error();
    if(Op==='exit'){exiting=true;sessionStorage.removeItem('panel')}

  } catch {el('error').textContent=tr('処理できませんでした。状態を確認してもう一度お試しください。')}
  finally {pending=false;await refresh()}
}
el('form').onsubmit=e=>{
  e.preventDefault();
  if(dirty||saving||!credentialReady){tab(true);return}
  act('start','',true);
};
el('add').onclick=()=>act('install','',true);
el('agree').onchange=()=>el('share').disabled=!el('agree').checked;
el('share').onclick=()=>{if(localShare&&!linuxBlocked&&!needsHTTPS&&el('agree').checked) act('share','',true)};
el('stop').onclick=()=>act('stop');
el('close').onclick=()=>{if(confirm(tr('配信と共有を停止して終了しますか？')))act('exit')};
el('copy').onclick=async()=>{
  try {await navigator.clipboard.writeText(el('url').value);el('feedback').textContent=tr('コピーしました')}
  catch {el('url').select();el('feedback').textContent=tr('Ctrl+C でコピー')}
};
let localShare=false,needsHTTPS=false,linuxBlocked=onLinux;
function linuxAccess(rows){
 if(!onLinux)return;
 const issue=rows.find(row=>row.LinuxStep);
 linuxBlocked=!!issue||!rows.length||!rows[0].OK||!rows.some(row=>row.Label==='Serve'&&row.OK);
 el('linuxAccess').hidden=!issue;
 if(!issue)return;
 el('linuxTitle').textContent=tr(issue.Label);
 el('linuxDetail').textContent=tr(issue.Detail);
 el('linuxShell').hidden=!issue.Command;
 el('linuxCommand').value=issue.Command||'';
 el('linuxCopy').textContent=tr('コピー');
 el('linuxGuide').href=issue.LinuxStep==='operator'?'https://tailscale.com/docs/reference/troubleshooting/linux/linux-operator-permission':'https://tailscale.com/docs/install/linux';
}
function updateHTTPS(){
  el('httpsSetup').hidden=!localShare || !needsHTTPS;
  el('consentBox').hidden=!localShare || needsHTTPS || linuxBlocked;
  if(needsHTTPS||linuxBlocked){
    el('agree').checked=false;
    el('share').disabled=true;
  }
}
el('httpsCheck').onclick=diagnose;
async function diagnose(){
  const button=el('recheck'), list=el('checks'), stamp=el('checkedAt');
  if(button.disabled || el('diagnosis').hidden || document.hidden || exiting) return;
  button.disabled=true;
  el('httpsCheck').disabled=true;
  el('httpsHint').textContent=tr('確認中…');
  stamp.textContent=tr('確認中…');
  try {
    const r=await fetch('/diagnostics',{headers,cache:'no-store',signal:AbortSignal.timeout(6500)});
    if(!r.ok) throw Error();
    const rows=await r.json();
    linuxAccess(rows);
    const httpsOK=rows.some(row=>row.Label==='HTTPS' && row.OK);
    if(!httpsOK)el('httpsReady').hidden=true;
    else if(needsHTTPS)el('httpsReady').hidden=false;
    needsHTTPS=rows.some(row=>row.NeedsHTTPS) || (needsHTTPS && !httpsOK);
    updateHTTPS();
    el('httpsHint').textContent=needsHTTPS?(rows[0]?.OK?tr('設定済みの場合は少し待ってから再診断してください。'):tr('PC の Tailscale 接続を確認し、再診断してください。')):'';
    if(rows[0]?.OK && !el('tsInstall').disabled)el('tsResult').textContent='';
    el('tsOffer').hidden=!rows[0]?.Missing;
    if(!rows[0]?.OK && rows.length && !el('tsHelp').dataset.shown){
      el('tsHelp').open=true;
      el('tsHelp').dataset.shown='yes';
    }
    list.replaceChildren(...rows.map(row=>{
      const line=document.createElement('p'), label=document.createElement('strong');
      label.textContent=(row.OK?'✓ ':tr('要確認 · '))+tr(row.Label);
      if(!row.OK) label.className='warn';
      line.append(label,document.createTextNode(tr(row.Detail)));
      return line;
    }));
    stamp.textContent=tr('最終確認 ')+new Date().toLocaleTimeString()+tr(' · 1分ごとに更新');
  }catch{
    linuxAccess([]);updateHTTPS();
    el('tsOffer').hidden=true;
    list.replaceChildren();
    stamp.textContent=tr('診断できません。管理画面の接続を確認し、再診断してください。');
    el('httpsHint').textContent=stamp.textContent;
  }finally{button.disabled=false;el('httpsCheck').disabled=false}
}
el('tsInstall').onclick=()=>act('installTS','',true);
el('recheck').onclick=diagnose;
setInterval(diagnose,60000);
document.addEventListener('visibilitychange',diagnose);
(async function poll(){
  await refresh();
  if(!exiting || !el('end').hidden) setTimeout(poll,1200);
})();

// Only the local, authenticated panel can change the set of browser environments.
let screenRows=[],screenEditing='',changingScreens=false;
async function loadScreens(){
 if(changingScreens||el('running').hidden)return;
 try{
  const r=await fetch('/profiles',{headers,cache:'no-store'});
  if(!r.ok)return;
  const rows=await r.json();
  if(changingScreens||JSON.stringify(screenRows)===JSON.stringify(rows))return;
  screenRows=rows;
  el('screenRows').replaceChildren(...rows.map(x=>{
   const row=document.createElement('div'),label=document.createElement('span');
   const state={running:tr('稼働中'),starting:tr('起動中'),stopping:tr('停止中…'),stopped:tr('停止中')}[x.State];
   label.textContent=x.Name+' · '+state+(x.Auto?' · '+tr('自動起動'):'')+' · '+(x.FixedResolution?(x.Width||(activeSettings||saved).Width)+' × '+(x.Height||(activeSettings||saved).Height):tr('自動解像度'))+(x.Error?' · '+tr(x.Error):'');
   row.append(label);
   function button(name,handler,disabled=false){
    const b=document.createElement('button');b.textContent=name;b.onclick=handler;b.disabled=disabled;row.append(b);
   }
   const stopped=x.State==='stopped';
   button(tr('編集'),()=>editScreen(x));
   button(stopped?tr('起動'):tr('停止'),()=>{
    if(stopped||confirm(x.Name+'\n'+tr('この配信を停止しますか？')))changeScreen({ID:x.ID,Op:stopped?'start':'stop'});
   },!stopped&&x.State!=='running');
   button(tr('削除'),()=>{
    if(confirm(x.Name+'\n'+tr('一覧から削除しますか？ 保存データはPCに残り、再登録しても自動復元されません。')))changeScreen({ID:x.ID,Op:'delete'});
   },!stopped||rows.length===1);
   return row;
  }));
 }catch{}
}
function editScreen(x={}){
 screenEditing=x.ID||'';
 el('screenName').value=x.Name||'';
 el('screenAuto').checked=x.Auto??true;
 el('screenOffline').checked=!!x.Offline;
 el('screenError').textContent='';
 el('screenForm').hidden=false;el('screenName').focus();
}
async function changeScreen(body){
 if(changingScreens)return;
 changingScreens=true;
 try{
  const r=await fetch('/profiles',{method:'POST',headers:{...headers,'Content-Type':'application/json'},body:JSON.stringify(body)});
  if(!r.ok)throw Error();
  el('screenError').textContent='';
  if(['add','edit','delete'].includes(body.Op))el('screenForm').hidden=true;
 }catch{el('screenError').textContent=tr('設定を変更できません。名前の重複、稼働状態を確認してください。')}
 finally{changingScreens=false;loadScreens()}
}
el('newScreen').onclick=()=>editScreen();
el('cancelScreen').onclick=()=>{el('screenForm').hidden=true};
el('screenForm').onsubmit=e=>{
 e.preventDefault();
 const values={ID:screenEditing,Op:screenEditing?'edit':'add',Name:el('screenName').value,Auto:el('screenAuto').checked,Offline:el('screenOffline').checked};
 changeScreen(values);
};
setInterval(loadScreens,1700);

const updateText = (ja,en) => uiLang==='ja' ? ja : en;
const checkButton=el('updateCheck'), applyButton=el('updateApply'), updateResult=el('updateResult');
el('appVersion').textContent='Tailtomy Browser '+appVersion;
checkButton.textContent=updateText('更新を確認','Check for updates');
applyButton.textContent=updateText('更新して再起動','Update and restart');
let offeredVersion='', offeredDigest='';
const updateNotes=el('updateNotes');
updateNotes.textContent=updateText('変更内容','Release notes');
async function hostUpdate(apply){
  if(exiting||checkButton.disabled)return;
  if(apply){
    if(dirty||saving){updateResult.textContent=updateText('先に設定を保存してください。','Save your settings first.');return}
    if(!offeredVersion||!confirm(updateText(
      offeredVersion+' に更新します。すべての配信と共有を終了し、保存済みの自動起動・自動共有設定で再起動します。続けますか？',
      'Install '+offeredVersion+'? All streams and sharing will stop. The app will restart using your saved AutoStart and AutoShare settings.'
    )))return;
  }
  checkButton.disabled=true;
  applyButton.hidden=updateNotes.hidden=true;
  updateResult.textContent=apply?updateText('ダウンロード・検証中…','Downloading and verifying…'):updateText('GitHub に確認中…','Checking GitHub…');
  try{
    const r=await fetch('/update/'+(apply?'apply':'check'),{method:'POST',headers:{...headers,'Content-Type':'application/json'},body:JSON.stringify({Latest:offeredVersion,Digest:offeredDigest})});
    if(r.status===409){updateResult.textContent=updateText('配信の状態が落ち着いてから、更新を再確認してください。','Wait for a stable app state and check again.');return}
    if(!r.ok)throw Error();
    const result=await r.json();
    if(apply){
      exiting=true;
      sessionStorage.removeItem('panel');
      updateResult.textContent=result.Latest+updateText(' に更新しました。再起動後の管理画面をお使いください。',' installed. Use the new dashboard after restart.');
    }else{
      offeredVersion=result.Latest===result.Current?'':result.Latest;
      offeredDigest=result.Digest;
      updateNotes.href='https://github.com/Tailtomy/tailtomy-browser/releases/tag/'+encodeURIComponent(offeredVersion);
      applyButton.hidden=updateNotes.hidden=!offeredVersion;
      updateResult.textContent=offeredVersion?updateText('利用可能な更新　','Available update ')+offeredVersion:updateText('新しいバージョンはありません。','No newer version available.');
    }
  }catch{
    updateResult.textContent=apply?updateText('更新完了を確認できません。バージョンとフォルダーの書き込み権限を確認してください。','Could not confirm installation. Check the version and folder permissions.'):updateText('更新情報を取得できません。時間をおいて再試行してください。','Could not check for updates. Try again later.');
  }finally{checkButton.disabled=exiting}
}
checkButton.onclick=()=>hostUpdate(false);
applyButton.onclick=()=>hostUpdate(true);
