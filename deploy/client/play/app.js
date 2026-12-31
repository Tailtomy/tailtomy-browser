'use strict';
const $=s=>document.querySelector(s), main=$('main'), dialog=$('dialog'), stream=$('#stream');
const profile=()=>lib?.active||{};
let pages=[];
const ofKind=kind=>pages.filter(p=>p.kind===kind);
const pageFor=key=>pages.find(p=>p.key===key);
const pageItems=p=>items.filter(i=>i.section===p.key);
const firstPage=kind=>pages.find(p=>p.kind===kind);
const visible=kind=>!!firstPage(kind);
function buildPages(){
 const cfg=profile();
 const defaults=['task','growth','exchange','material','event','bookmark'].map(kind=>({kind,title:cfg.labels?.[kind]||baseLabels[kind]}));
 pages=(cfg.pages??defaults).filter(p=>!cfg.hidden?.includes(p.kind)).map(p=>({...p,key:p.id?'p:'+p.id:p.kind}));
 for(const k of Object.keys(labels))delete labels[k];
 Object.assign(labels,baseLabels,cfg.labels);
 for(const p of pages)labels[p.key]=p.title;
}
// Explicit assignments belong to their source layout. Standard mode shows all records.
function sectionFor(i){
 if(!profile().pages||!i.pageId)return firstPage(i.kind);
 if((i.pageOwner||i.sourceID)!==lib.activeId)return;
 return pages.find(p=>p.kind===i.kind&&p.id===i.pageId);
}
const weekdays=uiLang==='en'?['Sun','Mon','Tue','Wed','Thu','Fri','Sat']:[...'日月火水木金土'];
const labels={},baseLabels={home:tr('ホーム'),task:tr('タスク'),growth:tr('目標'),exchange:tr('チェック'),more:tr('その他'),event:tr('イベント'),material:tr('リソース'),bookmark:tr('ブックマーク'),templates:tr('テンプレート'),notify:tr('監視・通知'),backup:tr('バックアップ')};
const paths=['M3 10L12 3L21 10V21H15V14H9V21H3Z','M4 6L6 8L10 4M13 6H21M4 16L6 18L10 14M13 16H21','M12 21V11Q12 3 21 3Q21 12 12 12M12 16Q3 16 3 7Q12 7 12 16','M3 7H21L17 3M21 17H3L7 21','M4 4H10V10H4ZM14 4H20V10H14ZM4 14H10V20H4ZM14 14H20V20H14Z'];
const cycles={day:tr('毎日'),week:tr('毎週'),month:tr('毎月'),days:tr('曜日指定'),once:tr('一度だけ')}, kinds=['task','growth','material','exchange','event','bookmark'];
const esc=s=>String(s??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const btn=(a,t,k='',c='')=>`<button type="button" class="${c}" data-a="${a}" data-k="${esc(k)}">${esc(t)}</button>`;
let lib,mon={},page='home',filter='',items=[],day,week,weekday,saving=false,toastTimer,previewURL,previewTime,query='';
const iso=t=>new Date(t).toISOString().slice(0,10);
function clock(now=Date.now()){
 const t=now+(9-(profile().dailyResetHour||0))*3600000;
 day=iso(t);weekday=new Date(t).getUTCDay();week=iso(t-(weekday+6)%7*86400000);
}
const period=i=>i.cycle==='week'?week:i.cycle==='month'?day.slice(0,7):i.cycle==='once'||i.kind==='growth'||i.kind==='event'?'once':day;
const countKey=i=>i.key+'|'+(i.cycle||'')+'|'+period(i);
const count=i=>lib.personal.counts[countKey(i)]||0;
const done=i=>count(i)>=(i.target||1);
const active=i=>(!i.start||i.start<=day)&&(!i.end||i.end>=day)&&(i.cycle!=='days'||(i.days||'').includes(String(weekday)));
const newID=()=>'m-'+Array.from(crypto.getRandomValues(new Uint8Array(12)),n=>n.toString(16).padStart(2,'0')).join('');
const shortTime=t=>t?new Date(t).toLocaleString(uiLang==='ja'?'ja-JP':'en-US',{timeZone:'Asia/Tokyo',month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',second:'2-digit'}):'—';
function toast(s){
 const box=$('output');(dialog.open?dialog:document.body).append(box);box.textContent=s;box.hidden=false;clearTimeout(toastTimer);toastTimer=setTimeout(()=>box.hidden=true,3600);
}
dialog.addEventListener('close',()=>{const o=$('output');if(o)document.body.append(o)});
function modal(title,body){
 if($('output'))document.body.append($('output'));
 dialog.innerHTML=`<div class="row"><h2>${esc(title)}</h2>${btn('close',tr('閉じる'),'','flat')}</div>${body}`;
 if(!dialog.open)dialog.showModal();dialog.scrollTop=0;
}
async function api(body,path='data'){
 const r=await fetch(path,{method:body?'POST':'GET',headers:{'X-RBR-Play':'1','Content-Type':'application/json'},body:body?JSON.stringify(body):undefined,cache:'no-store'});
 if(r.status===401||r.status===403)throw Error(tr('接続の認証を確認し、ページを開き直してください。'));
 if(!r.headers.get('content-type')?.includes('application/json'))throw Error(tr('PCとの接続を確認してください。'));
 const v=await r.json();if(!r.ok)throw Error(tr(v.error)||tr('保存できませんでした。'));return v;
}
async function change(op,fields={},message=tr('保存しました')){
 if(saving)return;
 saving=true;
 try{
 lib=await api({op,rev:lib.rev,...fields});dialog.close();if(['region','activate','remove','restore'].includes(op))mon=await api(null,'monitor');render();if(message)toast(message);
 }finally{saving=false}
}
function write(fn,msg){
 const personal=structuredClone(lib.personal);fn(personal);return change('write',{personal},msg);
}
function project(){
 buildPages();applyLayout();
 clock();const p=lib.personal;
 items=Object.entries(p.items).map(([key,i])=>({...i,key}));
 for(const s of lib.sources)for(const i of s.pack.items||[]){
 const key='t:'+s.pack.id+':'+i.id;
 if(p.hide[key])continue;
 const defaultCycle=s.pack.profile?.pages?.find(pg=>pg.id===i.pageId)?.cycle;
 items.push({...i,...p.patch[key],key,base:i,source:s.pack.title,sourceID:s.pack.id,defaultCycle});
 }
 for(const i of items){
  const dest=sectionFor(i);
  i.section=dest?.key;
  i.target=i.target||1;
  if(!i.cycle)i.cycle=i.defaultCycle|| (i.kind==='exchange'?'month':i.kind==='task'?'day':'once');
 }
 items.sort((a,b)=>({高:0,低:2}[a.priority]??1)-({高:0,低:2}[b.priority]??1)||(a.end||a.deadline||'9999').localeCompare(b.end||b.deadline||'9999','ja'));
}
const list=k=>items.filter(i=>i.kind===k&&(!profile().pages||i.section));
const progress=(n,total)=>`<progress max="${total||1}" value="${Math.min(n,total)}"></progress>`;
function needs(i){
 return (i.needs||'').split('\n').filter(v=>v.trim()).map(line=>{
 const [name,num,where]=line.split(/[|｜]/).map(v=>v.trim());return {name,num:Number(num)||0,where};
 });
}
function required(title){
 return list('growth').filter(i=>!done(i)).flatMap(needs).filter(v=>v.name===title).reduce((n,v)=>n+v.num,0);
}
function needRow({name,num,where}){
 const mat=list('material').find(m=>m.title===name),left=Math.max(0,num-(mat?.owned||0));
 return `<div class="row"><span>${esc(name)} <small>${esc(where)}　${mat?.owned||0} / ${num}</small></span>${btn(mat?'edit':'stock',left?tr('不足 ')+left:tr('確保済み'),mat?.key||name,'flat')}</div>`;
}
function card(i){
 const k=i.key,n=count(i),stock=i.kind==='material',mark=i.kind==='bookmark',target=stock?Math.max(i.target,required(i.title)):i.target;
 const cycle=i.cycle==='days'?weekdays.filter((_,idx)=>i.days?.includes(idx)).join('・'):cycles[i.cycle];
 const tags=[i.category,i.priority==='高'?tr('優先'):'',i.kind==='task'||i.kind==='exchange'?cycle:'',i.start&&i.start+' 〜',i.end&&i.end+tr(' まで'),i.deadline&&tr('期限 ')+i.deadline].filter(Boolean);
 return `<article><div class="row"><div>${tags.map(t=>`<span class="tag">${esc(t)}</span>`).join('')}<h3>${esc(i.title)}</h3></div>${btn('edit',tr('編集'),k,'flat')}</div>
 ${i.kind==='growth'?`<p>${esc(i.stage||tr('未設定'))}　→　${esc(i.goal||tr('目標未設定'))}</p>${needs(i).map(needRow).join('')}`:''}
 ${i.note?`<p>${esc(i.note)}</p>`:''}
 ${stock?`<div class="row"><strong>${tr('所持')} ${i.owned||0} / ${target}</strong><span class="warn">${target>(i.owned||0)?tr('あと ')+(target-(i.owned||0)):tr('確保済み')}</span></div>${progress(i.owned||0,target)}`:!mark&&target>1?progress(n,target):''}
 <div class="actions">${i.url?btn('url',tr('開く ↗'),k):''}
 ${stock?btn('stockEdit',tr('所持数を変更'),k,'push'):mark?'':`${target>1?btn('minus','−',k)+`<span class="count">${n} / ${target}</span>`+(done(i)?'':btn('plus','＋',k)):''}${btn(done(i)?'undo':'finish',done(i)?tr('完了を取り消す'):target>1?tr('一括完了'):tr('完了'),k,done(i)?'push':'push primary')}`}</div></article>`;
}
function cards(arr){
 const pending=arr.filter(i=>!active(i)&&['task','event','exchange'].includes(i.kind)),current=arr.filter(i=>!pending.includes(i));
 const complete=current.filter(i=>!['material','bookmark'].includes(i.kind)&&done(i));
 const open=current.filter(i=>!complete.includes(i));
 const fold=(v,t)=>v.length?`<details><summary>${t}　${v.length}${tr('件')}</summary>${v.map(card).join('')}</details>`:'';
 return open.map(card).join('')+fold(complete,tr('完了済み'))+fold(pending,tr('期間外・対象曜日外'));
}
const fullRegion={left:0,top:0,right:100,bottom:100,matchPercent:75};
const monitorRegion=()=>lib?.monitorOverride||profile().region||fullRegion;
function regionText(r){
 const bounds=r.left===0&&r.right===100?(r.top===0&&r.bottom===100?tr('全画面'):r.top===0&&r.bottom===50?tr('上半分'):r.top===50&&r.bottom===100?tr('下半分'):''):'';
 return (bounds||('X '+r.left+'–'+r.right+'% / Y '+r.top+'–'+r.bottom+'%'))+' · '+tr('一致率')+' ≥ '+r.matchPercent+'%';
}
function regionEditor(){
 const current=monitorRegion();
 const fields=[['left',tr('左端')],['right',tr('右端')],['top',tr('上端')],['bottom',tr('下端')]];
 modal(tr('静止判定の設定'),`<form id="areaForm">
 <div class="actions">${[tr('全画面'),tr('上半分'),tr('下半分')].map((t,i)=>btn('presetArea',t,i)).join('')}</div>
 <div class="area-layout"><svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><rect id="selection"/></svg>
 <div class="split">${fields.map(([key,t])=>`<label>${t} %<input name="${key}" type="number" inputmode="numeric" min="0" max="100" required value="${current[key]}"></label>`).join('')}</div></div>
 <small>${tr('左上を0%として、幅と高さを各10%以上にしてください。プレビューも同じ範囲になります。')}</small>
 <label>${tr('一致率')} %<input name="matchPercent" type="number" inputmode="numeric" required min="1" max="100" value="${current.matchPercent}"></label>
 <p id="regionHint"></p><small>${tr('低いほど静止と判定しやすくなります。手動設定はテンプレートより優先されます。')}</small>
 <footer>${btn('resetArea',tr('手動設定を解除'))}<button type="submit" class="primary">${tr('保存')}</button></footer></form>`);
 const f=$('#areaForm'),read=()=>Object.fromEntries([...new FormData(f)].map(([k,v])=>[k,Number(v)]));
 f.oninput=()=>{
  const r=read(),w=r.right-r.left,h=r.bottom-r.top,valid=w>=10&&h>=10&&f.checkValidity();
  for(const [k,v] of Object.entries({x:r.left,y:r.top,width:valid?w:0,height:valid?h:0}))$('#selection').setAttribute(k,v);
  f.querySelector('[type=submit]').disabled=!valid;
  $('#regionHint').textContent=valid?(uiLang==='ja'?`64区画中、${Math.ceil(r.matchPercent*64/100)}区画以上が変化しなければ静止`:`Still when at least ${Math.ceil(r.matchPercent*64/100)} of 64 regions remain unchanged`):tr('範囲と一致率を確認してください。');
 };
 f.oninput();
 f.onsubmit=e=>{e.preventDefault();run(()=>change('region',{region:read()}))};
}
function monitorBlock(){
 return `<div class="row">${btn('nav',tr('監視・通知 ›'),'notify','flat')}${btn('toggle',mon.enabled?tr('監視 ON'):tr('監視 OFF'),'',mon.enabled?'primary':'')}</div><p>${tr('最終取得')}　${shortTime(mon.captured)}<br>${tr('停止検知')}　${shortTime(mon.stop)}</p><p>${mon.captured&&Date.now()-mon.captured>(profile().intervalSeconds||5)*3000?tr('取得が途切れています'):mon.enabled?mon.blocks<0?tr('判定準備中'):((64-mon.blocks)*100>=64*monitorRegion().matchPercent?tr('静止'):tr('変化あり'))+' ・ '+((64-mon.blocks)*100/64).toFixed(1)+'% '+tr('一致')+' ('+mon.blocks+tr(' / 64 区画が変化')+')':tr('プレビューのみ更新')}</p>`;
}
function pageMetric(p){
 const rows=pageItems(p).filter(active);
 const complete=rows.filter(done).length;
 const value=p.kind==='task'?complete+' / '+rows.length:['bookmark','material'].includes(p.kind)?rows.length:rows.length-complete;
 return `<button data-a="nav" data-k="${esc(p.key)}"><b>${value}</b><small>${esc(p.title)}</small></button>`;
}
function homeSection(p){
 const rows=pageItems(p);
 const heading=`<div class="head"><h2>${esc(p.title)}</h2>${btn('nav',tr('一覧 ›'),p.key,'flat')}</div>`;
 if(p.kind==='bookmark'){
  const quick=p===firstPage('bookmark');
  const extra=rows.filter(i=>!quick||!links().some(l=>l.url===i.url)).slice(0,5);
  return heading+'<div class="actions">'+(quick?quickLinks():'')+extra.map(i=>btn('url',i.title,i.key)).join('')+btn('add',tr('＋ 追加'),p.key)+'</div>';
 }
 const task=p.kind==='task';
 const cards=rows.filter(i=>active(i)&&!done(i)).slice(0,task?4:2).map(card).join('');
 return heading+(cards||'<p>'+(task?tr('残っているタスクはありません。'):tr('開催中のイベントはありません。'))+'</p>')+(task?btn('add','＋ '+p.title,p.key,'flat'):'');
}
const screenKey=location.pathname.match(/^\/play\/p\/([a-f0-9]{16})\//)?.[1]||'main';
const screenPath=id=>id==='main'?'/play/':'/play/p/'+id+'/';
let screenList=[];
function screenLabel(){
 const current=screenList.find(x=>x.ID===screenKey);
 return current?`<div class="current-screen"><small>${tr('プロファイル')}</small><bdi>${esc(current.Name)}</bdi></div>`:'';
}
function screenPicker(){
 const i=screenList.findIndex(x=>x.ID===screenKey);
 if(i<0||screenList.length<2)return '';
 const adjacent=offset=>screenList[(i+offset+screenList.length)%screenList.length].ID;
 return btn('switchScreen','‹',adjacent(-1))+btn('screens',screenList[i].Name+'  ▾')+btn('switchScreen','›',adjacent(1));
}
let screenRequest=0;
async function refreshScreens(){
 const request=++screenRequest;
 const response=await fetch('/play/screens',{headers:{'X-RBR-Play':'1'},cache:'no-store'});
 if(!response.ok)return;
 const list=await response.json();
 if(request!==screenRequest||!Array.isArray(list))return;
 if(!list.some(x=>x.ID===screenKey)){location.replace('/play/');return}
 if(JSON.stringify(list)===JSON.stringify(screenList))return;
 screenList=list;
 const headerProfile=$('#headerProfile');
 headerProfile.textContent=list.length===1?list[0].Name:'';
 headerProfile.hidden=list.length!==1;
 const picker=$('#screenPicker');
 if(picker){picker.innerHTML=screenPicker();picker.hidden=list.length<2}
 const label=$('#menuScreen');
 if(label)label.innerHTML=screenLabel();
 controls.get('screens').hidden=list.length<2;
}
function switchScreen(id,play){
 if(id===screenKey){dialog.close();return}
 if(!screenList.some(x=>x.ID===id))return;
 location.replace(screenPath(id)+(play?'?view=stream':''));
}
function home(){
 const metrics=profile().pages?pages.slice(0,3):['task','exchange','growth'].map(firstPage).filter(Boolean);
 return `<div id="screenPicker" ${screenList.length<2?'hidden':''}>${screenPicker()}</div><div class="head"><h1>${tr('今日の予定')}</h1><small>${day.replaceAll('-','/')}（${weekdays[weekday]}）</small></div>
 <div class="metrics">${metrics.map(pageMetric).join('')}</div>
 ${!items.length&&!lib.active?`<article><h2>${tr('リストを作りましょう')}</h2><p>${tr('サンプルは後からまとめて解除できます。')}</p><div class="actions">${btn('sample',tr('サンプルを試す'),'','primary')}${btn('add',tr('手入力で始める'),'task')}</div></article>`:''}
 <div class="home"><section><button class="preview" data-a="stream"><span>${tr('配信を開く　▶')}</span><img hidden alt="${tr('配信プレビュー')}"></button><div id="monitor">${monitorBlock()}</div>
 ${ofKind('bookmark').map(homeSection).join('')}</section>
 <section>${pages.filter(p=>p.kind==='task'||p.kind==='event').map(homeSection).join('')}</section></div>`;
}

const file=(id,t)=>`<label class="file">${t}<input type="file" id="${id}" accept="${id==='upload'?'.yaml,.yml,':''}.json,application/json"></label>`;
function templates(){
 return `<article><h2>${tr('配信レイアウト')}</h2><p>${esc(lib.sources.find(s=>s.pack.id===lib.activeId)?.pack.title||tr('標準'))}</p><p>${tr('登録後に「適用」を押すと配信画面と監視条件が切り替わります。')}</p><div class="actions">${btn('design',tr('新規作成'))}${lib.active?btn('activate',tr('標準に戻す')):''}</div></article><article><h2>${tr('テンプレートを取り込む')}</h2><p>${tr('登録前に内容を確認できます。変更した項目と回数は同じIDで引き継ぎます。')}</p><div class="actions">${btn('sample',tr('サンプルを試す'))}${file('upload',tr('JSON / YAML を選択'))}</div></article>
 <article><h2>${tr('URLから購読')}</h2><p>${tr('信頼できる GitHub の公開JSON / YAMLを指定します。自動更新は配信開始時と毎日 8:50（日本時間）です。')}</p><input id="feed" type="url" placeholder="https://raw.githubusercontent.com/…"><div class="actions">${btn('fetch',tr('内容を確認'),'','primary')}</div></article>
 <div class="head"><h2>${tr('登録中')}　${lib.sources.length}${tr('件')}</h2></div>
 ${lib.sources.map(s=>{
 const p=s.pack,hidden=(p.items||[]).filter(i=>lib.personal.hide['t:'+p.id+':'+i.id]);
 return `<article><span class="tag">v${p.revision} ・ ${p.items?.length||0}${tr('件')}</span><h3>${esc(p.title)}</h3><p>${esc(s.url||tr('ファイル・サンプル'))}</p><p>${esc(s.checked)}　${esc(tr(s.message))}</p><div class="actions">
 ${p.profile?btn('use',tr('適用'),p.id,'primary')+btn('design',tr('編集'),p.id)+btn('downloadPack',tr('書き出し'),p.id):''}
 ${s.url?btn('auto',tr('自動更新 ')+(s.auto?'ON':'OFF'),p.id)+btn('refresh',tr('今すぐ更新'),p.id):''}
 ${s.previous?btn('rollback',tr('前の版に戻す'),p.id):''}${btn('remove',tr('登録解除'),p.id,'flat danger')}</div>
 ${hidden.length?`<details><summary>${tr('非表示の項目')}</summary>${hidden.map(i=>btn('unhide',i.title+tr(' を戻す'),'t:'+p.id+':'+i.id)).join('')}</details>`:''}</article>`;
 }).join('')}
 <article><h2>${tr('テンプレートを作成')}</h2><p>${tr('手入力した項目から作成します。個人の進捗・所持数・メモ・URLは含みません。共有前に内容を確認してください。')}</p>${btn('export',tr('JSONを書き出す'))}</article>`;
}
const footerID=p=>p.id||p.kind;
function footerPages(defaults=false){
 const custom=defaults?null:lib.footers?.[lib.activeId||''];
 const ids=custom??profile().footer;
 if(ids)return ids.map(id=>pages.find(p=>footerID(p)===id)).filter(Boolean);
 return profile().pages?pages.slice(0,3):pages.filter(p=>['task','growth','exchange'].includes(p.kind));
}
let footerDraft;
function editFooter(){
 footerDraft=footerPages();
 modal(tr('フッター設定'),`<p>${tr('ホームとその他の間に最大3件を表示します。↑ ↓ で順番を変更できます。')}</p>
 <div id="footerList"></div><footer>${btn('footerReset',tr('初期設定に戻す'),'','flat')}${btn('footerSave',tr('保存'),'','primary push')}</footer>`);
 drawFooter();
}
function drawFooter(){
 const selected=footerDraft??footerPages(true);
 const control=(a,p,title,symbol,disabled)=>`<button type="button" data-a="${a}" data-k="${esc(p.key)}" aria-label="${esc(p.title+' '+title)}" ${disabled?'disabled':''}>${symbol}</button>`;
 const remaining=pages.filter(p=>!selected.includes(p));
 $('#footerList').innerHTML=`<h3>${tr('表示するカテゴリ')} · ${selected.length}/3</h3>`+
 selected.map((p,n)=>`<div><strong>${n+1}. ${esc(p.title)}</strong>${control('footerUp',p,tr('上へ移動'),'↑',!n)}${control('footerDown',p,tr('下へ移動'),'↓',n===selected.length-1)}${control('footerRemove',p,tr('外す'),tr('外す'))}</div>`).join('')+
 (remaining.length?`<h3>${tr('追加できるカテゴリ')}</h3>`:'')+
 remaining.map(p=>`<div><span>${esc(p.title)}</span>${control('footerAdd',p,tr('＋ 追加'),tr('＋ 追加'),selected.length>=3)}</div>`).join('');
}
function updateFooter(a,k){
 if(a==='footerReset')footerDraft=null;
 else{
  footerDraft??=footerPages(true);
  const p=pageFor(k),n=footerDraft.indexOf(p);
  if(a==='footerAdd'&&p&&n<0&&footerDraft.length<3)footerDraft.push(p);
  else if(n>=0){
   const to=n+(a==='footerUp'?-1:1);
   if(a==='footerRemove')footerDraft.splice(n,1);
   else if(footerDraft[to])[footerDraft[n],footerDraft[to]]=[footerDraft[to],footerDraft[n]];
  }
 }
 drawFooter();
}
function render(){
 project();
 const current=pageFor(page);
 if(!current&&(kinds.includes(page)||!Object.hasOwn(baseLabels,page)))page='home';
 const primary=footerPages();
 const tabs=['home',...primary.map(p=>p.key),'more'];
 const icons={home:0,task:1,growth:2,exchange:3,more:4,material:3,event:1,bookmark:1};
 $('nav').innerHTML=tabs.map(k=>`<button data-a="nav" data-k="${esc(k)}" class="${(tabs.includes(page)?page:'more')===k?'on':''}"><svg viewBox="0 0 24 24"><path d="${paths[icons[pageFor(k)?.kind||k]]}"/></svg><span>${esc(labels[k])}</span></button>`).join('');
 if(page==='home'){main.innerHTML=home();preview();return}
 let h=`<div class="head"><h1>${esc(labels[page])}</h1>${current?btn('add',tr('＋ 追加'),page,'primary'):''}</div>`;
 if(page==='more'){
 h+=btn('editBar',tr('配信画面の設定')+' ›','','footerSettings');
 if(pages.length)h+=btn('editFooter',tr('フッター設定')+' ›','','footerSettings');
 const secondary=pages.filter(p=>!primary.includes(p));
 const hints={templates:tr('取り込み・自動更新'),notify:tr('停止検知・テスト'),backup:tr('保存・復元')};
 const tile=(k,hint)=>`<button data-a="nav" data-k="${esc(k)}">${esc(labels[k])}　›<small>${esc(hint)}</small></button>`;
 h+='<div class="grid">'+secondary.map(p=>tile(p.key,pageItems(p).length+tr('件')+' ・ '+baseLabels[p.kind])).join('')+Object.entries(hints).map(([k,hint])=>tile(k,hint)).join('')+'</div>';
 }else if(page==='templates')h+=templates();
 else if(page==='backup')h+=`<article><h2>${tr('プレイヤーのデータ')}</h2><p>${tr('予定、進捗、メモ、URL、テンプレートを含みます。配信パスワードや通知先は含みません。ご自身で安全に保管してください。')}</p><div class="actions">${btn('backup',tr('保存する'),'','primary')}${file('restore',tr('復元用JSONを選択'))}</div></article>`;
 else if(page==='notify')h+=`<article id="monitor">${monitorBlock()}</article><article><h2>${tr('静止判定の設定')}</h2><p>${captureSummary({...profile(),region:monitorRegion()})}</p><div class="preview"><span>${tr('配信プレビュー')}</span><img hidden alt="${tr('配信プレビュー')}"></div><div class="row"><small>${lib.monitorOverride?tr('手動設定'):tr('標準 / テンプレート')}</small>${btn('editArea',tr('範囲・一致率を変更'))}</div></article><article><h2>${tr('iPhoneへの通知')}</h2><p>${tr('Safariからホーム画面に追加し、そのアイコンから開いてください。通知先は最後に登録した1台です。')}</p><p>${mon.subscribed?tr('登録済み'):tr('未登録')}　${esc(tr(mon.message))}</p><div class="actions">${btn('subscribe',mon.subscribed?tr('この端末で再登録'):tr('通知を許可'),'','primary')}${mon.subscribed?btn('test',tr('テスト通知'))+btn('unsubscribe',tr('登録解除'),'','danger'):''}</div></article>`;
 else{
 const kind=current.kind,all=pageItems(current),cats=[...new Set(all.map(i=>i.category).filter(Boolean))];
 if(!cats.includes(filter))filter='';
 if(kind==='growth')for(const m of ofKind('material'))h+=btn('nav',profile().pages?m.title+' ›':tr('リソースと不足数 ›'),m.key,'flat');
 if(kind==='material'&&current===firstPage('material'))h+='<p>'+tr('同名のリソースを目標ごとに合計し、手動の目標数と大きい方を表示します。')+'</p>'+list('growth').filter(i=>!done(i)).flatMap(needs).filter(v=>!list('material').some(i=>i.title===v.name)).map(needRow).join('');
 if(['task','exchange'].includes(kind))h+='<p>'+String(profile().dailyResetHour||0).padStart(2,'0')+tr(':00 日本時間切り替え ・ 週は月曜、月は1日')+'</p>';
 if(cats.length)h+='<div class="tabs">'+['',...cats].map(c=>btn('filter',c||tr('すべて'),c,c===filter?'on':'')).join('')+'</div>';
 h+=cards(all.filter(i=>!filter||i.category===filter))||`<article><p>${tr('まだ登録されていません。')}</p>${btn('nav',tr('テンプレートから追加 ›'),'templates','flat')}</article>`;
 }
 main.innerHTML=h;if(page==='notify')preview();
}
const field=(name,t,v='',type='text',attrs='')=>`<label>${t}<input name="${name}" type="${type}" value="${esc(v)}" ${attrs}></label>`;
const select=(name,t,v,opts)=>`<label>${t}<select name="${name}">${Object.entries(opts).map(([k,s])=>`<option value="${esc(k)}" ${v===k?'selected':''}>${esc(s)}</option>`).join('')}</select></label>`;
const area=(name,t,v)=>`<label>${t}<textarea name="${name}" rows="2" maxlength="3500">${esc(v)}</textarea></label>`;
const number=(name,t,n,min=1)=>field(name,t,n,'number',`required min="${min}" max="999999" inputmode="numeric"`);
const options=arr=>Object.fromEntries(arr.map(s=>[s,tr(s)]));
function webAddress(raw) {
  if (typeof raw !== 'string' || !/^https?:\/\/[^/?#]/i.test(raw) || /[\x00-\x20\x7f\\]/.test(raw)) return null;
  try {
    const u = new URL(raw);
    return !u.username && !u.password && u.href.length <= 4096 ? u.href : null;
  } catch { return null; }
}
function edit(i,stockOnly=false){
 const k=i.kind,isTask=['task','exchange'].includes(k),existing=!!i.key;
 const id=i.key||newID();
 const dest=pageFor(i.section)||firstPage(k);
 const cats=[...new Set([...(dest?pageItems(dest):list(k)).map(x=>x.category),...(k==='growth'?(profile().categories||[]):[])].filter(Boolean))];
 const choices=ofKind(k);

 let h=field('title',tr('名前'),i.title,'text','required maxlength="100"')+field('category',tr('カテゴリ（選択・自由入力）'),i.category,'text','list="cats" maxlength="60"')+'<datalist id="cats">'+cats.map(c=>`<option value="${esc(c)}"></option>`).join('')+'</datalist>';
 if(profile().pages&&choices.length>1)h=select('pageId',tr('ページ'),dest.id,Object.fromEntries(choices.map(p=>[p.id,p.title])))+h;
 if(k==='growth')h+='<div class="split">'+field('stage',tr('現在'),i.stage,'text','list="levels"')+field('goal',tr('目標'),i.goal,'text','list="levels"')+'</div><datalist id="levels">'+(profile().stages||[]).map(l=>`<option value="${esc(l)}"></option>`).join('')+'</datalist>'+area('needs',tr('必要リソース（1行ごとに リソース名 | 個数 | 入手先）'),i.needs);
 if(isTask)h+='<div class="split">'+select('cycle',tr('繰り返し'),i.cycle||dest?.cycle||(k==='task'?'day':'month'),cycles)+number('target',tr('目標回数'),i.target||1)+'</div><div id="days" class="actions">'+weekdays.map((d,n)=>`<label><input type="checkbox" name="dow" value="${n}" ${i.days?.includes(n)?'checked':''}>${d}</label>`).join('')+'</div>';
 if(k==='material')h+='<div class="split">'+number('owned',tr('所持数'),i.owned||0,0)+number('target',tr('目標数'),i.target||1)+'</div>';
 if(isTask||k==='event')h+='<div class="split">'+field('start',tr('開始日'),i.start,'date')+field('end',tr('最終日（含む）'),i.end,'date')+'</div>';
 if(['growth','task','event'].includes(k))h+=select('priority',tr('優先度'),i.priority||'標準',options(['高','標準','低']))+field('deadline',tr('目標期限'),i.deadline,'date');
 h+=field('url',tr('リンク（HTTP / HTTPS）'),i.url,'url',k==='bookmark'?'required':'');
 if(k==='bookmark'&&!document.documentElement.dataset.offline)h+='<button type="button" id="readPage">'+tr('現在のページを取得')+'</button><p role="status" id="readStatus">'+tr('配信中のWebページのURLを入力します。保存は手動です。')+'</p>';
 h+=area('note',tr('メモ'),i.note);
 if(stockOnly)h=number('owned',tr('所持数'),i.owned||0,0);
 modal(stockOnly?i.title:(dest?.title||labels[k])+(existing?tr('を編集'):tr('を追加')),`<form>${h}${i.base?`<p>${tr('配布元')}　${esc(i.source)}<br>${tr('編集した欄だけ個人設定を優先します。')}</p>${btn('reset',tr('個人設定を戻す'),id,'flat')}`:''}<footer>${existing&&!stockOnly?btn('delete',i.base?tr('非表示'):tr('削除'),id,'danger'):''}<button class="primary">${tr('保存')}</button></footer></form>`);
 const form=$('dialog form');
 const reader=form.querySelector('#readPage');
 if(reader)reader.onclick=async()=>{
   const field=form.elements.url,status=form.querySelector('#readStatus'),before=field.value;
   reader.disabled=true;
   status.textContent=tr('配信先のページを確認中…');
   try{
     const {url}=await api({op:'current'});
     if(!form.isConnected||!dialog.open)return;
     if(field.value!==before){status.textContent=tr('手入力した内容を残しました。');return}
     if(before&&before!==url&&!await confirmAction(tr('入力済みのリンクを次のURLに置き換えますか？'),tr('置き換える'),url)){status.textContent=tr('元のリンクを残しました。');return}
     if(!form.isConnected||!dialog.open||field.value!==before)return;
     field.value=url;
     status.textContent=tr('取得しました。認証コードや個人情報を含むURLは保存しないでください。');
   }catch(e){status.textContent=e.message}
   finally{reader.disabled=false}
 };
 if(isTask){
 const update=()=>$('#days').hidden=form.elements.cycle.value!=='days';form.elements.cycle.onchange=update;update();
 if(!existing&&form.elements.pageId)form.elements.pageId.onchange=()=>{
  form.elements.cycle.value=choices.find(p=>p.id===form.elements.pageId.value)?.cycle||(k==='task'?'day':'month');
  update();
 };
 }
 form.onsubmit=e=>{e.preventDefault();run(async()=>{
 const data=new FormData(form),v=Object.fromEntries(data);delete v.dow;
 for(const f in v)v[f]=v[f].trim();
 if(!stockOnly&&dest?.id){
  if(!existing||v.pageId&&v.pageId!==dest.id){
   v.pageId=v.pageId||dest.id;
   v.pageOwner=lib.activeId;
  }else delete v.pageId;
 }
 if(!stockOnly&&!v.title)throw Error(tr('名前を入力してください。'));
 if(v.url&&!webAddress(v.url))throw Error(tr('認証情報を含まないHTTP・HTTPSのURLを入力してください（変換後4096文字まで）。'));
 if(v.start&&v.end&&v.start>v.end)throw Error(tr('最終日を確認してください。'));
 if(isTask){v.days=data.getAll('dow').join('');if(v.cycle==='days'&&!v.days)throw Error(tr('曜日を選んでください。'))}
 if(v.needs&&needs(v).some(x=>!x.name||!Number.isInteger(x.num)||x.num<1||x.num>999999))throw Error(tr('リソース名 | 個数 | 入手先 の順に記入してください。'));
 for(const f of ['owned','target'])if(f in v)v[f]=Number(v[f]);
 await write(p=>{
 if(!i.base)p.items[id]={...p.items[id],kind:k,id,...v};
 else{
 const patch=p.patch[id]||{};
 for(const [f,value] of Object.entries(v)){
 const fallback={priority:'標準',owned:0,target:1};
 if(value===(i[f]??fallback[f]??''))continue;
 if(value===(i.base[f]??fallback[f]??''))delete patch[f];else patch[f]=value;
 }
 p.patch[id]=patch;
 }
 });
 })};
}

let pending;
async function review(pack,url=''){
 if(pack?.schema!==1||!Array.isArray(pack.items)||(!pack.items.length&&!pack.profile)||pack.items.length>500||pack.items.some(i=>!i?.title||!kinds.includes(i.kind)))throw Error(tr('テンプレートの形式を確認してください。'));
 pending={pack,url};
 const old=lib.sources.find(s=>s.pack.id===pack.id);
 modal(tr('取り込みの確認'),`<h3>${esc(pack.title)}　v${esc(pack.revision)}</h3><p>${pack.items.length}${tr('件')}　${old?tr('現在の v')+old.pack.revision+tr(' を更新します。'):tr('新しく登録します。')}</p>${profileDetails(pack.profile)}<ul>${pack.items.map(i=>`<li>${esc(labels[i.kind])} ・ ${esc(i.title)} ${esc(i.url)}</li>`).join('')}</ul>
 ${url&&!old?'<label><input id="auto" type="checkbox">'+tr(' 自動更新を有効にする')+'</label>':''}<footer>${btn('import',tr('取り込む'),'','primary')}</footer>`);
}
function download(name,object){
 const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([JSON.stringify(object,null,object===lib?0:2)],{type:'application/json'}));a.download=name+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),30000);
}
function exportPack(){
 const rows=Object.values(lib.personal.items).filter(i=>i.kind!=='bookmark').map(({owned,note,url,stage,status,pageId,pageOwner,...rest})=>rest);
 if(!rows.length)throw Error(tr('書き出せる手入力項目がありません。ブックマークは対象外です。'));
 modal(tr('テンプレートを書き出す'),`<form>${field('title',tr('名前'),tr('マイリスト'),'text','required maxlength="60"')}${field('id',tr('テンプレートID（更新時は同じIDを使用）'),'my-list','text','required pattern="[a-zA-Z0-9][a-zA-Z0-9_.\\-]{0,79}"')}${number('revision',tr('版番号（更新時は増やす）'),1)}<p>${rows.length}${tr('件 ・ ブックマークは除外します。')}</p><footer><button class="primary">${tr('ダウンロード')}</button></footer></form>`);
 $('dialog form').onsubmit=e=>{e.preventDefault();const obj=Object.fromEntries(new FormData(e.target));download(obj.id,{schema:1,...obj,revision:Number(obj.revision),items:rows});dialog.close()};
}
function run(fn){Promise.resolve().then(fn).catch(e=>toast(e.message||tr('操作に失敗しました。')))}
document.addEventListener('change',e=>run(async()=>{
 const f=e.target.files?.[0];if(!f)return;
 const id=e.target.id;e.target.value='';
 if(f.size>(id==='upload'?524288:24*1024*1024))throw Error(tr('ファイルが大きすぎます。'));
 if(id==='upload')return review(await api({op:'parse',text:await f.text()}));
 let v;try{v=JSON.parse(await f.text())}catch{throw Error(tr('JSONを読み取れません。'))}

 if(id==='restore'&&await confirmAction(tr('現在の記録をすべて置き換えます。自動更新と配信レイアウトは解除されます。復元しますか？'),tr('復元する')))await change('restore',{backup:v},tr('復元しました'));
}));
function nav(k){
 if(!Object.hasOwn(labels,k))return;
 page=k;filter='';location.hash=k;render();window.scrollTo(0,0);
}
function captureSummary(p){
 const interval=p.intervalSeconds||5,frames=p.frameCount||4;
 return regionText(p.region||fullRegion)+(uiLang==='ja'?` ・ ${interval}秒ごと ・ 直近${frames}枚（約${(frames-1)*interval}秒）`:` · every ${interval}s · ${frames} frames (~${(frames-1)*interval}s)`);
}
function profileDetails(p){
 if(!p)return '';
 const summary=(p.pages||[]).map(pg=>esc(pg.title)+' ('+esc(baseLabels[pg.kind])+')').join(' ・ ');
 return `${summary?'<p>'+summary+'</p>':''}<p>${captureSummary(p)}<br>${tr('起動ページ')} ・ ${esc(p.startUrl||tr('時計'))}<br>${tr('日付切り替え')} ・ ${p.dailyResetHour||0}:00 JST</p><p>${esc(p.message)}</p><ul>${links(p).map(i=>`<li>${esc(i.label)} ・ ${esc(i.url)}</li>`).join('')}</ul><small>${tr('起動URLはPC側でテンプレートを選んだ場合のみ次回から使用します。')}</small>`;
}
function design(source){
 const pack=source?structuredClone(source.pack):{schema:1,id:newID(),title:tr('マイリスト'),revision:1,profile:{position:'bottom',startUrl:'',homeUrl:'',homeLabel:'',shortcuts:[],dailyResetHour:0,intervalSeconds:5,frameCount:4,region:{...fullRegion}},items:[]};
 if(source){delete pack.profile.name;if(source.url){pack.id=newID();pack.revision=1}else pack.revision++}
 modal(tr('配信レイアウト'),'<form><p>'+tr('JSON または YAML を編集し、内容を確認して登録します。購読中の設定は別名で複製します。')+'</p><textarea id="layout" rows="15" spellcheck="false">'+esc(JSON.stringify(pack,null,2))+'</textarea><footer><button class="primary">'+tr('内容を確認')+'</button></footer></form>');
 $('dialog form').onsubmit=e=>{e.preventDefault();run(async()=>{
  const edited=await api({op:'parse',text:$('#layout').value});
  if(edited.profile&&source?.pack.profile?.name&&edited.id===source.pack.id)edited.profile.name=source.pack.profile.name;
  return review(edited);
 })};
}
function links(p=profile()){
 return [...(p.homeUrl?[{label:p.homeLabel||tr('ホーム'),url:p.homeUrl}]:[]),...(p.shortcuts||[])];
}
function quickLinks(){
 return document.documentElement.dataset.offline?'':links().map((v,i)=>btn('shortcut',v.label,String(i))).join('');
}
const bar=$('.stream-tools'),restoreBar=$('#restoreBar');
function streamBookmarks(){
 const online=!document.documentElement.dataset.offline;
 const groups=new Map();
 for(const item of list('bookmark')){
   const name=(ofKind('bookmark').length>1?labels[item.section]+' / ':'')+(item.category||tr('未分類'));
   if(!groups.has(name))groups.set(name,[]);
   groups.get(name).push(item);
 }
 let html='<div class="book-list">'+btn('bookmarkHere',online?tr('＋ 現在のページを登録'):tr('＋ ブックマークを追加'),'','primary');
 if(online)html+=quickLinks();
 for(const [name,entries] of groups){
   html+='<h3>'+esc(name)+'</h3>'+entries.map(i=>btn('url',i.title,i.key)).join('');
 }
 modal(tr('ブックマーク'),html+'</div>');
}
const tools=['back','forward','reload','scrollLeft','scrollRight','bookmarks','monitor'];
const controls=new Map([...bar.children].map(b=>[b.dataset.k||(b.dataset.a==='toggle'?'monitor':b.dataset.a),b]));
const storageKey='rbr.streamLayout.v1'+(screenKey==='main'?'':'.'+screenKey);
const viewport=matchMedia('(orientation: landscape)');
const orientationMode=()=>viewport.matches?'landscape':'portrait';
const panel=document.createElement('section');
panel.id='barEditor';panel.hidden=true;stream.append(panel);
let prefs,draft;
function defaults(){
 const p=profile(),order=[...new Set([...(p.buttons||[]),...tools])].filter(k=>tools.includes(k));
 const enabled=(p.buttons||tools).filter(k=>!k.startsWith('scroll'));
 return {order,enabled,side:p.position==='top'?'top':'bottom',hidden:p.position==='hidden',quick:false};
}
function readLayout(){
 let saved;
 try{saved=JSON.parse(localStorage.getItem(storageKey))}catch{}
 const result={};
 for(const mode of ['portrait','landscape']){
   const x=saved?.[mode],c=result[mode]=defaults();
   if(Array.isArray(x?.order)&&Array.isArray(x.enabled)){
     c.order=[...new Set([...x.order,...tools])].filter(k=>tools.includes(k));
     c.enabled=tools.filter(k=>x.enabled.includes(k));
     c.side=x.side==='top'?'top':'bottom';c.hidden=x.hidden===true;c.quick=x.quick===true;
   }else if(mode==='portrait'&&screenKey==='main'){
     try{
       const [side,hidden]=JSON.parse(localStorage.getItem('rbr.streamBar.'+(profile().name||'')+'.'+(profile().position||'bottom')));
       if(['top','bottom'].includes(side)){c.side=side;c.hidden=!!hidden}
     }catch{}
   }
 }
 return result;
}
const root=document.documentElement.dataset;
const modeOf=p=>p===draft&&draft?draft.turn:orientationMode();
viewport.addEventListener('change',()=>{if(prefs&&!draft)paint(prefs)});
function paint(p){
 const mode=modeOf(p),c=p[mode];
 stream.dataset.turn=mode;stream.dataset.bar=c.side;
 bar.hidden=c.hidden;restoreBar.hidden=!c.hidden;
 $('#quick').hidden=c.hidden||!c.quick;
 for(const k of [...c.order,'screens','closeStream','barMenu']){
   const b=controls.get(k);b.hidden=k==='screens'?screenList.length<2:tools.includes(k)&&!c.enabled.includes(k);bar.append(b);
 }
}
function applyLayout(){
 const quick=$('#quick');
 quick.innerHTML=quickLinks();
 // Keep the strip to one row. The star opens the complete list.
 if(quick.children.length>4){
   while(quick.children.length>3)quick.lastElementChild.remove();
   quick.insertAdjacentHTML('beforeend',btn('bookmarks',tr('すべて表示')));
 }
 prefs=readLayout();paint(draft||prefs);
}
function persist(p){
 prefs={portrait:p.portrait,landscape:p.landscape};
 try{localStorage.setItem(storageKey,JSON.stringify(prefs))}catch{toast(tr('この端末に設定を保存できませんでした。'))}
 paint(prefs);
}
// Reset stale per-profile Selkies overrides before connecting.
function primeReceiver(frame){
 const width=Number(root.width),height=Number(root.height);
 if(!width||!height)return;
 const url=new URL(frame.src);
 const prefix=(url.origin+url.pathname).replace(/[^a-zA-Z0-9._-]/g,'_')+'_';
 try{
   const fixed=root.fixed==='true';
   const opts={scaleLocallyManual:fixed,force_aligned_resolution:false,manual_resolution:fixed};
   if(fixed)Object.assign(opts,{manual_width:width,manual_height:height});
   else for(const key of ['manual_width','manual_height'])localStorage.removeItem(prefix+key);
   for(const [key,value] of Object.entries(opts)){
     localStorage.setItem(prefix+key,String(value));
   }
 }catch{} // The host enforces the size even without local storage.
}
// Selkies can use a worker canvas instead of a video element. Some clients
// also align both dimensions down to multiples of 16 (1368x808 -> 1360x800).
function surfaces(frame){
 const doc=frame?.contentDocument;
 if(!doc)return [];
 return [...doc.querySelectorAll('#videoStream,#videoWorkerCanvas,#videoCanvas')].filter(el=>el.getClientRects().length).map(el=>{
   const video=el.tagName==='VIDEO';
   return {el,video,w:video?el.videoWidth:el.width,h:video?el.videoHeight:el.height};
 });
}
function streamStatus(){
 const list=surfaces(stream.querySelector('iframe'));
 return list.map(({el,w,h,video})=>el.id+' '+w+'×'+h+(video?' · '+el.readyState+' · '+el.currentTime.toFixed(1)+'s':'')).join(' / ')||tr('映像を待っています');
}
// Only opening a stream or explicitly requesting a redraw connects.
function connectReceiver(){
 stream.querySelector('iframe')?.remove();
 if(stream.hidden)return;
 const frame=document.createElement('iframe');
 frame.title=tr('リモート配信');
 frame.allow="autoplay; fullscreen; accelerometer 'none'; gyroscope 'none'; magnetometer 'none'";
 frame.src=screenKey==='main'?'/':'/s/'+screenKey+'/';
 primeReceiver(frame);
 stream.append(frame);
}
function choices(p){
 const c=p[modeOf(p)],wide=modeOf(p)==='landscape';
 const row=(a,items,key)=>'<div class="bar-options">'+items.map(([v,t])=>btn(a,t,v,key===v?'primary':'')).join('')+'</div>';
 return (draft?row('turn',[['portrait',tr('縦画面')],['landscape',tr('横画面')]],draft.turn):'')+
 '<h3>'+tr('操作バーの位置')+'</h3>'+row('setBar',[['top',wide?tr('左側'):tr('上部')],['bottom',wide?tr('右側'):tr('下部')],['hidden',tr('非表示')]],c.hidden?'hidden':c.side)+
 btn('quickBar',tr('ブックマークバー')+'　'+(c.quick?'ON':'OFF'),'',c.quick?'primary':'');
}
function editBar(){
 const c=draft[modeOf(draft)],offset=panel.querySelector('article')?.scrollTop||0;
 paint(draft);
 panel.innerHTML='<div><h2>'+tr('配信画面の設定')+'</h2>'+btn('discardBar',tr('キャンセル'))+btn('saveBar',tr('保存'),'','primary')+'</div>'+
 '<article>'+choices(draft)+'<p>'+tr('向きごとに設定できます。ホームとメニューは固定です。')+'</p>'+
 c.order.map((k,i)=>'<div class="tool-row" data-tool="'+k+'"><label><input type="checkbox" '+(c.enabled.includes(k)?'checked':'')+'>'+esc(k==='monitor'?tr('停止監視'):controls.get(k).title)+'</label>'+
 (i?btn('upTool','↑',k):'<span></span>')+(i<c.order.length-1?btn('downTool','↓',k):'<span></span>')+'</div>').join('')+
 btn('resetBar',tr('初期設定に戻す'))+'</article>';
 panel.querySelector('article').scrollTop=offset;
}
panel.onchange=e=>{
 const k=e.target.closest('[data-tool]')?.dataset.tool;
 if(!draft||!tools.includes(k))return;
 const c=draft[modeOf(draft)];
 c.enabled=c.order.filter(v=>v===k?e.target.checked:c.enabled.includes(v));paint(draft);
};
function editor(open){
 draft=open?{...structuredClone(prefs),turn:orientationMode()}:null;
 stream.hidden=panel.hidden=!open;
 for(const el of [bar,$('#quick'),restoreBar])el.inert=open;
 if(open)editBar();else{panel.replaceChildren();paint(prefs);render()}
}
// A separate HTML dialog preserves the editor or bookmark list underneath.
let confirming=false;
async function confirmAction(question,accept,detail=''){
 if(confirming)return false;
 const box=document.createElement('dialog');
 box.setAttribute('aria-labelledby','confirmActionTitle');
 box.innerHTML=`<h2 id="confirmActionTitle">${esc(question)}</h2>
  <footer><button type="button" autofocus>${esc(tr('キャンセル'))}</button>
  <button type="button" class="primary">${esc(accept)}</button></footer>`;
 if(detail){
   const text=document.createElement('p');
   text.dir='ltr';text.textContent=detail;
   box.querySelector('footer').before(text);
 }
 box.querySelector('button').onclick=()=>box.close();
 box.querySelector('.primary').onclick=()=>box.close('accept');
 confirming=true;
 document.body.append(box);
 try{
   const closed=new Promise(resolve=>box.onclose=resolve);
   box.showModal();
   await closed;
   return box.returnValue==='accept';
 }finally{box.remove();confirming=false}
}
function openAddress(){
 if(document.documentElement.dataset.offline)return toast(tr('外部通信が無効です。'));
 modal(tr('接続先'),'<p id="connection" dir="ltr">'+tr('確認中…')+'</p><small>'+tr('接続先のドメインのみ表示します。')+'</small>'+
   '<form id="goAddress" autocomplete="off"><label>'+tr('新しいURL')+'<input required inputmode="url" enterkeyhint="go" placeholder="example.com" autocapitalize="none" autocorrect="off" spellcheck="false" dir="ltr"></label><footer><button class="primary" type="submit">'+tr('このタブで開く')+'</button></footer></form>');
 const form=$('#goAddress'),input=form.querySelector('input'),submit=form.querySelector('button');
 const status=$('#connection');
 const reading=api({op:'location'}).then(v=>{status.textContent=v.url||tr('WebページのURLはありません')}).catch(()=>{status.textContent=tr('接続先を確認できません')});
 dialog.addEventListener('close',()=>{input.value=''},{once:true});
 form.onsubmit=e=>{
   e.preventDefault();
   if(submit.disabled||stream.hidden)return;
   const raw=input.value.trim();
   const url=webAddress(/^[a-z][a-z0-9+.-]*:/i.test(raw)&&!(/^[\w.-]+:\d+(?:[/?#]|$)/.test(raw))?raw:'https://'+raw);
   if(!url||/^[/\\]/.test(raw))return toast(tr('認証情報を含まないHTTP・HTTPSのURLを入力してください。'));
   submit.disabled=true;
   run(async()=>{
     try{
       await reading;
       if(stream.hidden||!dialog.open||!form.isConnected)return;
       await api({op:'open',url});
       if(form.isConnected)dialog.close();
     }finally{submit.disabled=false}
   });
 };
 input.focus();
}
const streamMonitor=$('#streamMonitor');
let monitorVersion=0,monitorBusy=false;
function drawMonitor(){
 const known=typeof mon.enabled==='boolean';
 streamMonitor.disabled=monitorBusy||!known;
 streamMonitor.querySelector('b').textContent=monitorBusy||!known?'…':mon.enabled?'ON':'OFF';
 if(known)streamMonitor.setAttribute('aria-pressed',String(mon.enabled));
 else streamMonitor.removeAttribute('aria-pressed');
 streamMonitor.title=known?(mon.enabled?tr('停止監視をオフにする'):tr('停止監視をオンにする')):tr('監視状態を確認中');
}
function showStream(){
 if(!stream.hidden)return;
 dialog.close();stream.hidden=false;applyLayout();
 connectReceiver();drawMonitor();sync();
}
function closeStream(){stream.hidden=true;stream.querySelector('iframe')?.remove();if(lib)nav('home');else page='home';sync()}
async function preview(){
 const img=$('.preview img');
 if(!img||!mon.captured||!stream.hidden)return;
 if(previewURL&&previewTime===mon.captured){img.src=previewURL;img.hidden=false;$('.preview span').hidden=true;return}
 const at=mon.captured;
 try{
 const r=await fetch('preview',{headers:{'X-RBR-Play':'1'},cache:'no-store'});if(!r.ok)return;
 const blob=await r.blob();if(!img.isConnected||at!==mon.captured)return;
 if(previewURL)URL.revokeObjectURL(previewURL);
 previewTime=at;previewURL=URL.createObjectURL(blob);img.src=previewURL;img.hidden=false;$('.preview span').hidden=true;
 }catch{}
}
async function monitor(op,args={}){
 if(monitorBusy)return;
 monitorBusy=true;monitorVersion++;drawMonitor();
 try{
   mon=await api({op,...args},'monitor');
   if(stream.hidden&&lib)render();
   if(op==='toggle'&&!stream.hidden)toast(mon.enabled?tr('停止監視をオンにしました'):tr('停止監視をオフにしました'));
 }finally{monitorBusy=false;monitorVersion++;drawMonitor()}
}
async function subscribe(){
 if(!('serviceWorker'in navigator)||!('PushManager'in window)||!('Notification'in window)||location.protocol!=='https:')throw Error(tr('iPhoneのホーム画面に追加し、そこから開いてください。'));
 if(await Notification.requestPermission()!=='granted')throw Error(tr('通知が許可されていません。'));
 const reg=await navigator.serviceWorker.ready;
 const key=Uint8Array.from(atob(mon.publicKey.replace(/-/g,'+').replace(/_/g,'/')),c=>c.charCodeAt(0));
 let sub=await reg.pushManager.getSubscription();
 if(sub&&String(new Uint8Array(sub.options.applicationServerKey))!==String(key)){await sub.unsubscribe();sub=null}
 sub=sub||await reg.pushManager.subscribe({userVisibleOnly:true,applicationServerKey:key});
 await monitor('subscribe',{sub:sub.toJSON()});toast(tr('この端末を登録しました'));
}
async function action(a,k){
 const i=a==='shortcut'?links()[Number(k)]:items.find(v=>v.key===k),s=lib?.sources.find(v=>v.pack.id===k);
 switch(a){
 case 'screens':
   return modal(tr('配信先を切り替え'),'<div class="book-list">'+screenList.map(x=>btn('switchScreen',x.Name,x.ID,x.ID===screenKey?'primary':'')).join('')+'</div>');
 case 'switchScreen':return switchScreen(k,!stream.hidden);
 case 'editFooter':return editFooter();
 case 'footerUp':case 'footerDown':case 'footerRemove':case 'footerAdd':case 'footerReset':return updateFooter(a,k);
 case 'footerSave':return change('footer',{footer:footerDraft?.map(footerID)??null});
 case 'nav':return nav(k);
 case 'close':return dialog.close();
 case 'stream':return showStream();
 case 'bookmarks':return streamBookmarks();
 case 'bookmarkHere':
   edit({kind:'bookmark'});
   if($('#readPage'))await $('#readPage').onclick();
   return;
 case 'address':
   return openAddress();
 case 'editBar':return editor(true);
 case 'discardBar':return editor(false);
 case 'saveBar':persist(draft);return editor(false);
 case 'redrawStream':dialog.close();connectReceiver();return;
 case 'barMenu':
   return modal(tr('配信メニュー'),`<div id="menuScreen">${screenLabel()}</div>`+(root.offline?'':'<div class="book-list">'+btn('address',tr('接続先の確認・URL入力'))+'</div>')+btn('redrawStream',tr('映像を再描画'))+'<p><small>'+esc(streamStatus())+'</small></p>'+choices(prefs)+'<p><small>'+tr('非表示にしても、画面端の丸いボタンで戻せます。設定はこの端末に保存されます。')+'</small></p>');
 case 'turn':case 'setBar':case 'quickBar':case 'restoreBar':case 'upTool':case 'downTool':case 'resetBar':{
   const p=draft||prefs,mode=modeOf(p),c=p[mode];
   if(a==='turn'){if(!draft||!['portrait','landscape'].includes(k))return;draft.turn=k}
   else if(a==='resetBar')p[mode]=defaults();
   else if(a==='quickBar')c.quick=!c.quick;
   else if(a==='restoreBar')c.hidden=false;
   else if(a==='setBar'){c.hidden=k==='hidden';if(!c.hidden)c.side=k}
   else{
     const i=c.order.indexOf(k),j=i+(a==='upTool'?-1:1);
     if(i>=0&&j>=0&&j<c.order.length)[c.order[i],c.order[j]]=[c.order[j],c.order[i]];
   }
   if(draft)return editBar();
   dialog.close();persist(p);return;
 }
 case 'closeStream':return closeStream();
 case 'history':{
   if(stream.hidden||!['back','forward','reload','scrollLeft','scrollRight'].includes(k))return;
   const controls=stream.querySelectorAll('[data-a="history"]');
   controls.forEach(b=>b.disabled=true);
   try{
     if(!stream.hidden)await api({op:k});
   }finally{controls.forEach(b=>b.disabled=false)}
   break;
 }
 case 'filter':filter=k;return render();
 case 'add':return edit({kind:pageFor(k).kind,section:k,category:k===page?filter:''});
 case 'edit':return edit(i);
 case 'stock':return edit({kind:'material',title:k,target:required(k)||1});
 case 'stockEdit':return edit(i,true);
 case 'delete':
 if(await confirmAction(i.base?tr('この項目を非表示にしますか？'):tr('この項目を削除しますか？'),i.base?tr('非表示'):tr('削除')))return write(p=>{if(i.base)p.hide[k]=true;else{delete p.items[k];for(const key of Object.keys(p.counts))if(key.startsWith(k+'|'))delete p.counts[key]}},tr('リストから外しました'));break;
 case 'reset':if(await confirmAction(tr('この項目の編集と所持数を初期値に戻しますか？'),tr('初期値に戻す')))return write(p=>delete p.patch[k]);break;
 case 'unhide':return write(p=>delete p.hide[k]);
 case 'plus':case 'minus':case 'finish':case 'undo':
 clock();if(!active(i)&&['task','exchange','event'].includes(i.kind))throw Error(tr('対象期間外です。'));
 return write(p=>{
 const key=countKey(i),undo=key+'|before',n=count(i);
 if(a==='finish'){p.counts[undo]=n;p.counts[key]=i.target}
 else if(a==='undo'){p.counts[key]=Math.min(i.target-1,p.counts[undo]??Math.max(0,n-1));delete p.counts[undo]}
 else{p.counts[key]=Math.max(0,Math.min(i.target,n+(a==='plus'?1:-1)));delete p.counts[undo]}
 },a==='finish'?tr('完了を記録しました'):'');
 case 'shortcut':
 case 'url':{
 const url=webAddress(i.url);
 if(!url){modal(tr('リンクの確認'),'<p>'+tr('認証情報を含まないHTTP・HTTPSのURLを指定してください（変換後4096文字まで）。')+'</p>');break;}
 if(document.documentElement.dataset.offline){
 modal(tr('リンクの確認'),`<p>${tr('外部通信が無効です。')}</p><textarea readonly>${esc(i.url)}</textarea>${btn('copy',tr('コピー'),k)}`);break;
 }
 if(await confirmAction(tr('配信中のタブでこのリンクを開きますか？'),tr('このタブで開く'),url)){await api({op:'open',url});dialog.close();showStream()}break;
 }
 case 'copy':await navigator.clipboard.writeText(i.url);toast(tr('コピーしました'));break;
 case 'use':return modal(tr('配信レイアウト'),'<h3>'+esc(s.pack.title)+'</h3>'+profileDetails(s.pack.profile)+btn('activate',tr('適用'),k,'primary'));
 case 'activate':return change(a,{id:k});
 case 'downloadPack':return download(s.pack.id,s.pack);
 case 'design':return design(s);
 case 'sample':return review(await (await fetch(uiLang==='en'?'sample.en.json':'sample.json')).json());
 case 'fetch':toast(tr('テンプレートを確認しています…'));{const url=$('#feed').value.trim();return review(await api({op:'preview',url}),url)}
 case 'import':return change('import',{...pending,auto:!!$('#auto')?.checked},tr('取り込みました'));
 case 'auto':return change(a,{id:k,auto:!s.auto});
 case 'refresh':toast(tr('確認中…'));return change(a,{id:k},tr('更新結果をご確認ください'));
 case 'rollback':case 'remove':if(await confirmAction(a==='remove'?tr('このテンプレートの項目を一覧から外しますか？ 個人設定は保持します。'):tr('前の版に戻し、自動更新をオフにしますか？'),a==='remove'?tr('外す'):tr('前の版に戻す')))return change(a,{id:k});break;
 case 'export':return exportPack();
 case 'backup':return download('rbr-backup-'+day,lib);
 case 'editArea':return regionEditor();
 case 'resetArea':return change('region',{region:null});
 case 'presetArea':{
   const f=$('#areaForm');
   for(const [key,value] of Object.entries({left:0,right:100,top:k==='2'?50:0,bottom:k==='1'?50:100}))f.elements[key].value=value;
   f.oninput();return;
 }
 case 'toggle':return monitor('toggle',{enabled:!mon.enabled});
 case 'subscribe':return subscribe();
 case 'test':await monitor('test');toast(tr('通知サービスに送信しました'));break;
 case 'unsubscribe':if(await confirmAction(tr('登録済みの通知先を解除しますか？'),tr('登録解除')))return monitor('unsubscribe');break;
 }
}
document.addEventListener('click',e=>{
 const b=e.target.closest('[data-a]');if(!b||b.disabled||saving)return;
 run(async()=>{b.disabled=true;try{await action(b.dataset.a,b.dataset.k)}finally{b.disabled=false}});
});
window.addEventListener('hashchange',()=>{const k=location.hash.slice(1)||'home';if(lib&&k!==page&&Object.hasOwn(labels,k))nav(k)});
let syncing=false;
async function sync(){
 if(draft||syncing||saving||confirming||dialog.open||document.hidden||monitorBusy)return;
 syncing=true;
 try{
 const version=monitorVersion;
 if(!stream.hidden&&lib){
   if(bar.hidden)return;
   const state=await api(null,'monitor');
   if(version===monitorVersion&&!stream.hidden){mon=state;drawMonitor()}
   return;
 }
 const rev=lib?.rev,oldDay=day;
 const [v,m]=await Promise.all([api(),api(null,'monitor')]);
 if(saving||confirming||dialog.open||rev!==lib?.rev||version!==monitorVersion)return;
 lib=v;mon=m;drawMonitor();clock();
 if(v.rev!==rev||day!==oldDay)render();
 else if($('#monitor')){$('#monitor').innerHTML=monitorBlock();preview()}
 }catch(e){if(!stream.hidden)return;if(!lib)main.textContent=tr('読み込みに失敗しました。接続を確認して開き直してください。');else toast(tr('PCへの再接続を待っています'))}
 finally{syncing=false}
}
function intent(v){
 if(!v||Date.now()-v.openedAt>120000||sessionStorage.getItem('notice')===v.id)return;
 sessionStorage.setItem('notice',v.id);
 if(v.screen&&v.screen!==screenKey){
   if(/^(main|[a-f0-9]{16})$/.test(v.screen))location.replace(screenPath(v.screen)+'?view=stream');
   return;
 }
 showStream();
}
async function resume(){
 if(document.hidden)return;
 refreshScreens().catch(()=>{});
 sync();
 if('caches'in window){
 const cache=await caches.open('remote-browser-notification-intent'),r=await cache.match('/play/notification-intent');
 if(r){await cache.delete('/play/notification-intent');intent(await r.json())}
 }
}
if('serviceWorker'in navigator){
 navigator.serviceWorker.register('/play/sw.js?lang='+uiLang).catch(()=>{});
 navigator.serviceWorker.addEventListener('message',e=>{if(e.data?.type==='show-stream')intent(e.data.intent)});
}
const route=location.hash.slice(1);
if(Object.hasOwn(baseLabels,route)||route.startsWith('p:'))page=route;
document.addEventListener('visibilitychange',()=>run(resume));
window.addEventListener('focus',()=>run(resume));
refreshScreens().catch(()=>{});
setInterval(()=>{if(!document.hidden)refreshScreens().catch(()=>{})},5000);
sync().then(()=>{
 const q=new URLSearchParams(location.search);
 if(q.get('view')==='stream'){history.replaceState(null,'',screenPath(screenKey));intent({id:q.get('notice')||newID(),openedAt:Date.now()})}
});
setInterval(sync,5000);
