const a1 = document.getElementById('a1');
const a2 = document.getElementById('a2');
let active = a1;
let channels = [];
let allChannels = [];
let currentChannel = null;
let sleepTimer = null;
let favorites = JSON.parse(localStorage.getItem('awc_favs')||'[]');
let isPlaying = false;
let activeExtras = [];
let activeTimers = [];
let seekUpdating = false;
let currentDJAudio = null;
let currentDJPoints = [];
let contentMode = 'all';
let uiView = localStorage.getItem('awc_ui_view') || 'wheel';
let uiMode = 'classic';

let currentSegType='', currentSegState='', currentTrackTitle='', currentTrackArtist='', currentTrackLine='';
let currentTrackObj = null;
let adsOn=true, showSource=false, seekbarEnabled=true;

// ---- Audio quality toggle (Low-Bandwidth-Modus) ----
let audioQuality = localStorage.getItem('awc_audio_quality') || 'auto';
let autoDowngraded = false;
let qualityBufferStart = 0;
let preloadControllers = new Map();

const QUALITY_AUTO = 'auto';
const QUALITY_LOW = 'low';
const QUALITY_HQ = 'hq';

function streamUrl(url){
  if(!url) return url;
  url = url.replace(/[?&]q=low(&|$)/, '$1').replace(/[?&]q=low$/, '');
  const low = audioQuality === QUALITY_LOW || (audioQuality === QUALITY_AUTO && autoDowngraded);
  if(low){
    return url + (url.includes('?') ? '&q=low' : '?q=low');
  }
  return url;
}

function updateQualityButton(){
  const btn = document.getElementById('qualityBtn');
  if(!btn) return;
  let label = '';
  if(audioQuality === QUALITY_LOW) label = '📉 Low';
  else if(audioQuality === QUALITY_HQ) label = '🎧 HQ';
  else {
    label = autoDowngraded ? '📶 Auto (48k)' : '📶 Auto';
  }
  btn.textContent = label;
}

function toggleAudioQuality(){
  const pos = active.currentTime;
  const wasPlaying = isPlaying;
  if(audioQuality === QUALITY_AUTO){ audioQuality = QUALITY_LOW; autoDowngraded = false; }
  else if(audioQuality === QUALITY_LOW){ audioQuality = QUALITY_HQ; }
  else { audioQuality = QUALITY_AUTO; autoDowngraded = false; }
  localStorage.setItem('awc_audio_quality', audioQuality);
  updateQualityButton();
  const newSrc = streamUrl(active.src);
  if(newSrc !== active.src){
    active.src = newSrc;
    active.addEventListener('loadedmetadata', function onLm(){
      active.removeEventListener('loadedmetadata', onLm);
      try{ active.currentTime = pos; }catch(e){}
      if(wasPlaying){ active.play().catch(()=>{}); }
    }, {once:true});
    active.load();
  }
}

function initAutoQuality(){
  if(audioQuality !== QUALITY_AUTO) return;
  const conn = navigator.connection || navigator.mozConnection || navigator.webkitConnection;
  if(conn){
    if(conn.saveData === true){ autoDowngraded = true; updateQualityButton(); }
    const et = conn.effectiveType || '';
    if(['slow-2g','2g','3g'].includes(et)){ autoDowngraded = true; updateQualityButton(); }
  }
  qualityBufferStart = 0;
  active.addEventListener('waiting', onQualityWaiting);
  active.addEventListener('playing', onQualityPlaying);
  active.addEventListener('canplay', onQualityPlaying);
}

function onQualityWaiting(){
  if(audioQuality !== QUALITY_AUTO) return;
  qualityBufferStart = Date.now();
}
function onQualityPlaying(){
  if(audioQuality !== QUALITY_AUTO) return;
  if(qualityBufferStart > 0 && Date.now() - qualityBufferStart > 2500){
    autoDowngraded = true;
    updateQualityButton();
  }
  qualityBufferStart = 0;
}

function getStationName(){
  const ch = currentChannel? channels.find(c=>c.id===currentChannel) : null;
  return ch ? ch.name : '';
}

function updateDocumentTitle(){
  const playing = isPlaying && currentChannel;
  let main = currentTrackTitle || '';
  if(currentTrackObj && currentTrackObj.artist && currentTrackObj.artist !== 'Unknown'){
    main = currentTrackObj.artist + ' – ' + currentTrackTitle;
  }
  const station = getStationName();
  if(currentMode === 'mp3'){
    document.title = '▶ ' + main + ' | GTA MP3-Player';
  } else if(playing && main){
    document.title = '▶ ' + main + ' | ' + station;
  } else if(playing){
    document.title = '▶ ' + (currentTrackTitle || '') + ' | ' + station;
  } else if(currentChannel && !playing && currentTrackTitle){
    document.title = '⏸ ' + main + ' | ' + station;
  } else if(currentChannel && !playing){
    document.title = '⏸ ' + (currentTrackTitle || '') + ' | ' + station;
  } else {
    document.title = 'GTA Webradio';
  }
}

function abortPreload(key){
  const c = preloadControllers.get(key);
  if(c){ c.abort(); preloadControllers.delete(key); }
}
function abortAllPreloads(){
  preloadControllers.forEach(c=>c.abort());
  preloadControllers.clear();
}
function preloadSegment(url){
  if(!url) return;
  try{
    const u = new URL(url, window.location.origin);
    const key = u.pathname;
    abortPreload(key);
    const ctrl = new AbortController();
    preloadControllers.set(key, ctrl);
    fetch(url, { priority: 'low', signal: ctrl.signal }).then(()=>{
      preloadControllers.delete(key);
    }).catch(()=>{
      preloadControllers.delete(key);
    });
  }catch(e){}
}

const GENRES=["Rock, Metal & Punk","Pop, 80s & Wave","Hip-Hop, Rap & R&B","Electronic, Dance & Club","Funk, Soul, Disco & Jazz","Reggae & Dancehall","Latin & World","Country & Blues","Talk & Podcasts"];
const GAME_ORDER=["GTA 1","GTA 2","GTA III","GTA IV","GTA Liberty City Stories","GTA San Andreas","GTA Vice City","GTA Vice City Stories","GTA V","GTA VI"];
let selectedGames = new Set();
let selectedGenres = new Set();
let filterBarBuilt = false;

const volPanel = document.getElementById('volumePanel');
const muteBtn = document.getElementById('muteBtn');
const volFill = document.getElementById('volFill');
const volThumb = document.getElementById('volThumb');
const volNum = document.getElementById('volNum');

function setVol(v){
  a1.volume = v; a2.volume = v;
  const volEl = document.getElementById('volume');
  if (volEl) volEl.value = v;
  volFill.style.height = Math.round(v*100) + '%';
  volThumb.style.bottom = 'calc(' + Math.round(v*100) + '% - 1.5px)';
  volNum.textContent = Math.round(v*100);
  const svg = muteBtn.querySelector('svg');
  if(svg){ const paths = svg.querySelectorAll('path'); if(paths[1]) paths[1].style.display = v===0 ? 'none' : ''; if(paths[2]) paths[2].style.display = v===0 ? 'none' : ''; }
}
setVol(0.8);

let volDragging = false;
volPanel.addEventListener('pointerdown',e=>{ volDragging=true; volPanel.setPointerCapture(e.pointerId); setVolFromY(e.clientY); });
volPanel.addEventListener('pointermove',e=>{ if(volDragging) setVolFromY(e.clientY); });
volPanel.addEventListener('pointerup',e=>{ volDragging=false; volPanel.releasePointerCapture(e.pointerId); if(!volPanel.matches(':hover')) setTimeout(()=>volPanel.classList.add('hidden'),1200); });
volPanel.addEventListener('pointercancel',()=>{ volDragging=false; });
function setVolFromY(clientY){
  const r = volPanel.getBoundingClientRect();
  const track = r.top + 39;
  const h = 120;
  const v = Math.max(0, Math.min(1, 1 - (clientY - track) / h));
  setVol(Math.round(v*100)/100);
}
muteBtn.addEventListener('mouseenter',()=>{ volPanel.classList.remove('hidden'); });
muteBtn.addEventListener('mouseleave',()=>{ if(!volDragging) setTimeout(()=>volPanel.classList.add('hidden'),1200); });

function fmtTime(s){ if(!isFinite(s)) return '0:00'; const m=Math.floor(s/60); const sec=Math.floor(s%60); return m+':'+(sec<10?'0':'')+sec; }

function stopExtras(){
  activeExtras.forEach(a=>{ try{a.pause();a.src='';}catch(e){} });
  activeExtras=[];
  activeTimers.forEach(t=>clearTimeout(t));
  activeTimers=[];
  if(currentDJAudio){ try{currentDJAudio.pause();currentDJAudio.src='';}catch(e){} currentDJAudio=null; }
  currentDJPoints=[];
  abortAllPreloads();
}

async function loadSettings(){
  const r=await fetch('/api/settings');
  const s=await r.json();
  contentMode=s.contentMode;
  uiMode = s.ui;
  const settingsContainer = document.getElementById('settingsContent');
  settingsContainer.innerHTML='';
  const items=[['ads','Ads'],['news','News'],['dj','DJ'],['talk','Talk'],['jingles','Jingles'],['seek','Seek']];
  let anySelectable=false;
  items.forEach(([key,label])=>{
    const info=s[key];
    if(info.selectable!==true) return;
    anySelectable=true;
    const div=document.createElement('div');
    div.className='settings-item';
    div.innerHTML='<label><input type="checkbox" id="set_'+key+'" '+(info.enabled?'checked':'')+'> '+label+'</label>';
    settingsContainer.appendChild(div);
    const cb=document.getElementById('set_'+key);
    cb.addEventListener('change',async()=>{
      const body={}; body[key]={enabled:cb.checked};
      await fetch('/api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
      if(key==='seek'){
        const sb=document.getElementById('seekbar');
        if(sb) sb.disabled=!cb.checked;
      }
    });
  });
  const settingsWrap=document.getElementById('settings');
  if(settingsWrap) settingsWrap.style.display = anySelectable ? 'block' : 'none';
  const seekEnabled = s.seek.enabled;
  const sb=document.getElementById('seekbar');
  if(sb) sb.disabled=!seekEnabled;
  const viewSelect=document.getElementById('uiViewSelect');
  if(viewSelect){ viewSelect.value=uiView; viewSelect.addEventListener('change',()=>{ uiView=viewSelect.value; localStorage.setItem('awc_ui_view',uiView); applyView(); }); }
  const gp=document.getElementById('gamePicker');
  if(gp){
    const games=[...new Set(allChannels.map(c=>c.game))];
    if(games.length<=1){ gp.style.display='none'; }
    else { gp.style.display=''; }
  }
  const adsToggleEl=document.getElementById('adsToggle');
  const adsCenterBtn=document.getElementById('centerAdsToggle');
  const adsBtnEl=document.getElementById('adsBtn');
  const adsSelectable = s.ads && s.ads.selectable === true;
  if(adsToggleEl) adsToggleEl.style.display = adsSelectable ? 'flex' : 'none';
  if(adsCenterBtn) adsCenterBtn.style.display = adsSelectable ? '' : 'none';
  if(adsBtnEl) adsBtnEl.style.display = adsSelectable ? '' : 'none';
  const classicBtn=document.getElementById('classicUiBtn');
  if(classicBtn){
    if(uiMode==='select'){ classicBtn.style.display=''; }
    else { classicBtn.style.display='none'; }
  }
  document.getElementById('stripLabel').textContent = contentMode==='none' ? 'No channels' : 'Station';
  adsOn = s.ads && s.ads.enabled !== false;
  seekbarEnabled = s.seek.enabled !== false;
  applyChannelFilter();
}

async function loadChannels(){
  const r = await fetch('/api/channels');
  allChannels = await r.json();
  buildFilterBar();
  applyChannelFilter();
}
function mountMultiSelect(o){
  const wrap=document.getElementById(o.wrapId);
  if(!wrap) return null;
  if(document.getElementById(o.buttonId)) return null;
  const selected=o.selected || new Set();
  const btn=document.createElement('button');
  btn.type='button'; btn.id=o.buttonId;
  btn.className='multi-btn';
  const label=document.createElement('span'); label.className='multi-label';
  const arrow=document.createElement('span'); arrow.className='multi-arrow'; arrow.textContent='▾';
  btn.appendChild(label); btn.appendChild(arrow);
  const panel=document.createElement('div');
  panel.id=o.panelId;
  panel.className='multi-panel hidden';
  const reset=document.createElement('button');
  reset.type='button'; reset.className='multi-reset';
  reset.textContent='All';
  panel.appendChild(reset);
  const rel=document.createElement('div'); rel.className='multi-wrap';
  rel.appendChild(btn); rel.appendChild(panel);
  wrap.appendChild(rel);
  function currentOptions(){ return typeof o.getOptions==='function'? o.getOptions() : (o.options||[]); }
  function sync(){
    panel.querySelectorAll('input[type=checkbox]').forEach(cb=>{ cb.checked=selected.has(cb.value); });
    if(selected.size===0) label.textContent=o.allLabel;
    else if(selected.size===1) label.textContent=[...selected][0];
    else label.textContent=selected.size+' '+o.manyLabel;
  }
  function buildOptions(){
    panel.querySelectorAll('.multi-opt').forEach(n=>n.remove());
    currentOptions().forEach(v=>{
      const row=document.createElement('label');
      row.className='multi-opt';
      const cb=document.createElement('input'); cb.type='checkbox'; cb.value=v;
      const span=document.createElement('span'); span.textContent=v;
      row.appendChild(cb); row.appendChild(span);
      panel.appendChild(row);
    });
    sync();
  }
  reset.addEventListener('click', ()=>{ selected.clear(); sync(); if(o.onChange) o.onChange(); });
  btn.addEventListener('click', e=>{ e.stopPropagation(); document.querySelectorAll('.multi-panel').forEach(p=>{if(p!==panel)p.classList.add('hidden');}); panel.classList.toggle('hidden'); });
  panel.addEventListener('click', e=> e.stopPropagation());
  panel.addEventListener('change', e=>{
    const cb=e.target;
    if(cb && cb.type==='checkbox'){
      if(cb.checked) selected.add(cb.value); else selected.delete(cb.value);
      sync(); if(o.onChange) o.onChange();
    }
  });
  document.addEventListener('click', e=>{ if(!wrap.contains(e.target)) panel.classList.add('hidden'); });
  buildOptions();
  return {selected, refreshOptions: buildOptions};
}
function gamesList(){ return [...new Set(allChannels.map(c=>c.game))].sort((a,b)=>(GAME_ORDER.indexOf(a)===-1?99:GAME_ORDER.indexOf(a))-(GAME_ORDER.indexOf(b)===-1?99:GAME_ORDER.indexOf(b))); }
function buildFilterBar(){
  mountMultiSelect({wrapId:'gamePicker', buttonId:'wheelGamesBtn', panelId:'wheelGamesMenu',
    selected: selectedGames, getOptions:gamesList, allLabel:'All Games', manyLabel:'Games', onChange:()=>applyChannelFilter()});
  mountMultiSelect({wrapId:'genrePicker', buttonId:'wheelGenresBtn', panelId:'wheelGenresMenu',
    selected: selectedGenres, getOptions:()=>GENRES, allLabel:'All Genres', manyLabel:'Genres', onChange:()=>applyChannelFilter()});
  const rb=document.getElementById('randomBtn');
  if(rb && !rb.dataset.bound){
    rb.dataset.bound='1';
    rb.addEventListener('click', ()=>{
      if(!channels.length) return;
      const pool = currentChannel? channels.filter(c=>c.id!==currentChannel) : channels;
      const src = pool.length? pool : channels;
      selectChannel(src[Math.floor(Math.random()*src.length)].id);
    });
  }
  const qb=document.getElementById('qualityBtn');
  if(qb && !qb.dataset.bound){
    qb.dataset.bound='1';
    qb.addEventListener('click', toggleAudioQuality);
  }
  updateQualityButton();
}
function applyChannelFilter(){
  const viewEl = document.getElementById(uiView === 'wheel' ? 'wheelView' : 'listView');
  const otherEl = document.getElementById(uiView === 'wheel' ? 'listView' : 'wheelView');
  channels = allChannels.filter(c=>{
    if(selectedGames.size && !selectedGames.has(c.game)) return false;
    if(selectedGenres.size && !selectedGenres.has(c.genre)) return false;
    if(contentMode==='select' || contentMode.startsWith('select:')){
      const tf=document.getElementById('typeFilter');
      const typeFilter = tf ? tf.value : 'all';
      if(typeFilter!=='all' && c.type!==typeFilter) return false;
    }
    return true;
  });
  if(uiView==='wheel' && channels.length>50){
    uiView='list';
    localStorage.setItem('awc_ui_view','list');
  }
  if(viewEl) viewEl.classList.remove('hidden');
  if(otherEl) otherEl.classList.add('hidden');
  const vs=document.getElementById('uiViewSelect'); if(vs) vs.value=uiView;
  const vb=document.getElementById('viewWheel'); const lb=document.getElementById('viewList');
  if(vb&&lb){ vb.classList.toggle('active', uiView==='wheel'); lb.classList.toggle('active', uiView==='list'); }
  if(uiView==='list') renderListStations(); else renderStations();
  const countEl=document.getElementById('stationsCount');
  if(countEl) countEl.textContent=channels.length+' stations';
  updateWheelCenter();
}
function applyView(){
  document.getElementById('wheelView').classList.add('hidden');
  document.getElementById('listView').classList.add('hidden');
  document.getElementById(uiView === 'wheel' ? 'wheelView' : 'listView').classList.remove('hidden');
  const vb=document.getElementById('viewWheel'); const lb=document.getElementById('viewList');
  if(vb&&lb){ vb.classList.toggle('active', uiView==='wheel'); lb.classList.toggle('active', uiView==='list'); }
  if(uiView==='list') renderListStations();
}
document.getElementById('viewWheel').addEventListener('click',()=>{ uiView='wheel'; localStorage.setItem('awc_ui_view','wheel'); applyView(); });
document.getElementById('viewList').addEventListener('click',()=>{ uiView='list'; localStorage.setItem('awc_ui_view','list'); applyView(); });

function logoBadge(ch){
  const badge=document.createElement('div');
  badge.className='logo-badge';
  const name=ch.name||'';
  const initials=name.split(/\s+/).map(w=>w[0]).filter(Boolean).slice(0,2).join('').toUpperCase()||'?';
  badge.textContent=initials;
  badge.title=ch.name;
  return badge;
}
function renderStations(){
  const container=document.getElementById('wheelContainer');
  container.querySelectorAll('.wheel-btn').forEach(b => b.remove());
  const n=Math.max(channels.length,1);
  const wheelSize=parseFloat(getComputedStyle(container).width)||600;
  const iconSize=Math.min(wheelSize*2.985/(n+2.985), wheelSize*0.16);
  container.style.setProperty('--wheel-size', wheelSize+'px');
  container.style.setProperty('--icon-size', iconSize+'px');
  const r=(wheelSize-iconSize)/2;
  channels.forEach((ch,index)=>{
    const btn=document.createElement('button');
    btn.type='button';
    btn.className='wheel-btn'+(ch.dead?' dead':'');
    btn.setAttribute('aria-label',ch.name+(ch.dead?' (invalid link)':''));
    btn.addEventListener('click',()=>selectChannel(ch.id));
    const angle=((90+(360/n)*index)%360)*(Math.PI/180);
    const cos=Math.cos(angle).toFixed(4);
    const sin=Math.sin(angle).toFixed(4);
    const cx=wheelSize/2+r*cos;
    const cy=wheelSize/2+r*sin;
    btn.style.left=cx+'px';
    btn.style.top=cy+'px';
    btn.style.width=iconSize+'px';
    btn.style.height=iconSize+'px';
    const wrap=document.createElement('div');
    wrap.className='wheel-icon-wrap';
    wrap.style.width=iconSize+'px';
    wrap.style.height=iconSize+'px';
    if(ch.logo){
      const img=document.createElement('img');
      img.src=ch.logo.startsWith('/') ? ch.logo : '/stream/'+ch.pack+'/'+ch.logo;
      img.alt='';
      img.className='wheel-img';
      wrap.appendChild(img);
    } else {
      wrap.appendChild(logoBadge(ch));
    }
    btn.appendChild(wrap);
    container.appendChild(btn);
  });
  updateWheelCenter();
}
function renderListStations(){
  const grid=document.getElementById('stationGrid');
  grid.innerHTML='';
  channels.forEach((ch,index)=>{
    const li=document.createElement('li');
    li.className='station-card'+(ch.dead?' dead':'');
    li.addEventListener('click',()=>selectChannel(ch.id));
    const wrap=document.createElement('div');
    wrap.className='card-img-wrap';
    if(ch.logo){
      const img=document.createElement('img');
      img.className='card-img';
      img.src=ch.logo.startsWith('/') ? ch.logo : '/stream/'+ch.pack+'/'+ch.logo;
      img.alt='';
      wrap.appendChild(img);
    } else {
      wrap.appendChild(logoBadge(ch));
    }
    const info=document.createElement('div'); info.className='card-info';
    const name=document.createElement('span'); name.className='card-name'; name.textContent=ch.name;
    const desc=document.createElement('span'); desc.className='card-desc card-text-xs'; desc.textContent=ch.type||'\u00a0';
    const status=document.createElement('span'); status.className='card-status';
    info.appendChild(name); info.appendChild(desc); info.appendChild(status);
    li.appendChild(wrap); li.appendChild(info);
    grid.appendChild(li);
  });
}
function updateWheelCenter(){
  const centerName=document.getElementById('centerName');
  const centerDesc=document.getElementById('centerDesc');
  const centerLabel=document.getElementById('centerLabel');
  const centerTrack=document.getElementById('centerTrack');
  const centerProgress=document.getElementById('centerProgress');
  const centerControls=document.getElementById('centerControls');
  const centerNotice=document.getElementById('centerNotice');
  if(!currentChannel){
    centerLabel.textContent='Tune in';
    centerName.textContent='Pick a station';
    centerDesc.textContent=channels.length+' stations on the wheel';
    centerTrack.textContent='';
    centerProgress.classList.add('hidden');
    centerControls.innerHTML='<button type="button" id="centerPlay" class="play-btn">Play</button>';
    centerNotice.textContent='';
    const cb0=document.getElementById('centerBadge');
    if(cb0) cb0.textContent='';
    const pb=document.getElementById('centerPlay');
    if(pb) pb.addEventListener('click',togglePlay);
    return;
  }
  const ch=channels.find(c=>c.id===currentChannel);
  if(!ch) return;
  const cb=document.getElementById('centerBadge');
  if(cb){
    const badgeText = [currentTrackObj && currentTrackObj.game || (ch && ch.game), currentTrackObj && currentTrackObj.genre || (ch && ch.genre), (currentTrackObj && currentTrackObj.station && currentTrackObj.station !== (ch && ch.name)) ? ('via ' + currentTrackObj.station) : ''].filter(Boolean).join(' · ');
    cb.textContent = badgeText;
  }
  const segType = currentSegType || '';
  const segState = currentSegState || '';
  centerLabel.textContent = segType==='legacy' && !seekbarEnabled ? 'Live' : 'Now playing';
  centerName.textContent = currentTrackTitle || ch.name;
  centerDesc.textContent = currentTrackArtist || ch.name;
  centerTrack.textContent = currentTrackLine || '';
  if(isPlaying && active.duration){
    centerProgress.classList.remove('hidden');
  } else {
    centerProgress.classList.add('hidden');
  }
  let ctl='';
  ctl+='<button type="button" id="centerPlayPause" class="play-pause-btn">'+(isPlaying?'&#9632;&#9632;':'&#9658;')+'</button>';
  ctl+='<button type="button" id="centerNext" class="segment-btn square">Next</button>';
  ctl+='<button type="button" id="centerFav" class="segment-btn square">'+(favorites.includes(currentChannel)?'&#9733;':'&#9734;')+'</button>';
  if(showSource){ ctl+='<button type="button" id="centerSource" class="segment-btn square">Source</button>'; }
  if(typeof adsOn !== 'undefined' && document.getElementById('adsBtn') && document.getElementById('adsBtn').style.display !== 'none'){ ctl+='<button type="button" id="centerAdsToggle" class="segment-btn square">Ads</button>'; }
  ctl+='<button type="button" id="centerMuteVol" class="segment-btn volume-btn">Speaker</button>';
  centerControls.innerHTML=ctl;
  const pp=document.getElementById('centerPlayPause');
  if(pp) pp.addEventListener('click',togglePlay);
  const nx=document.getElementById('centerNext');
  if(nx) nx.addEventListener('click',()=>{ stopExtras(); playNext(true); });
  const fav=document.getElementById('centerFav');
  if(fav) fav.addEventListener('click',()=>{
    if(!currentChannel) return;
    if(favorites.includes(currentChannel)) favorites=favorites.filter(x=>x!==currentChannel);
    else favorites.push(currentChannel);
    localStorage.setItem('awc_favs',JSON.stringify(favorites));
    updateWheelCenter();
  });
  const srcBtn=document.getElementById('centerSource');
  if(srcBtn) srcBtn.addEventListener('click',()=>{});
  const adsBtn2=document.getElementById('centerAdsToggle');
  if(adsBtn2){
    adsBtn2.addEventListener('click',()=>{
      const body={ads:{enabled:!adsOn}};
      fetch('/api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
      adsOn=!adsOn;
      updateWheelCenter();
    });
  }
  const mv=document.getElementById('centerMuteVol');
  if(mv){
    mv.addEventListener('click',()=>{ toggleMute(); volPanel.classList.toggle('hidden'); });
  }
}

async function selectChannel(id){
  currentChannel=id;
  stopExtras();
  try{ a1.pause(); a1.currentTime=0; a1.src=''; }catch(e){}
  try{ a2.pause(); a2.currentTime=0; a2.src=''; }catch(e){}
  active=a1;
  isPlaying=false;
  currentSegType=''; currentSegState=''; currentTrackTitle=''; currentTrackArtist=''; currentTrackLine='';
  document.getElementById('tracklistContent').innerHTML='';
  const ch=channels.find(c=>c.id===id);
  if(ch && ch.name === 'Independence FM'){
    const pid = wpActivePlaylistId || Object.keys(userPlaylists)[0];
    const pl = pid ? userPlaylists[pid] : null;
    const songs = (pl && Array.isArray(pl.tracks)) ? pl.tracks : [];
    try {
      await fetch('/api/independence', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(songs)
      });
    } catch(e) {}
  }
  if(ch && (ch.type==='podcast'||ch.type==='playlist')){
    loadTracklist(ch);
  }
  updateWheelCenter();
  if(uiView==='list'){
    document.querySelectorAll('.station-card').forEach(card=>{ card.classList.remove('active'); });
  }
  try{ a1.load(); a2.load(); }catch(e){}
  playNext(false);
}

async function loadTracklist(ch){
  const r=await fetch('/api/channel/'+encodeURIComponent(ch.id));
  const data=await r.json();
  const list = (ch.type==='podcast') ? (data.episodes||[]) : (data.tracks||[]);
  const container=document.getElementById('tracklistContent');
  container.innerHTML='';
  list.forEach((it,i)=>{
    const div=document.createElement('div');
    div.className='tracklist-item'+(i===0?' active':'');
    const num=document.createElement('span'); num.className='track-num'; num.textContent=String(i+1).padStart(2,'0');
    const title=document.createElement('span'); title.className='track-title'; title.textContent=it.t||it.title||'Track '+(i+1);
    div.appendChild(num); div.appendChild(title);
    div.addEventListener('click',()=>{ playTrack(ch, it); });
    container.appendChild(div);
  });
  const drawer=document.getElementById('tracklistDrawer');
  const overlay=document.getElementById('drawerOverlay');
  drawer.classList.remove('translate-x-full');
  overlay.classList.remove('hidden');
}
function playTrack(ch, it){
  stopExtras();
  try{ active.pause(); active.currentTime=0; }catch(e){}
  const vol=parseFloat(document.getElementById('volume').value||'0.8');
  const url=streamUrl('/stream/'+ch.pack+'/'+it.k);
  active.src=url;
  active.load();
  active.volume=vol;
  active.play().catch(e=>console.error('play failed',e));
  isPlaying=true;
  currentTrackTitle=it.t||it.title||'';
  currentTrackArtist=ch.name;
  currentTrackLine='';
  currentSegType=ch.type; currentSegState='track';
  updateWheelCenter();
  updateNowPlayingStrip();
  updateDocumentTitle();
  closeDrawer('tracklistDrawer');
}

async function playNext(advance = false, retry = 0){
  if(!currentChannel) return;
  stopExtras();
  const low = audioQuality === QUALITY_LOW || (audioQuality === QUALITY_AUTO && autoDowngraded);
  const baseUrl = '/api/channel/'+encodeURIComponent(currentChannel)+'/next' + (advance ? '?advance=1' : '');
  const url = baseUrl + (low ? (baseUrl.includes('?') ? '&q=low' : '?q=low') : '');
  const r = await fetch(url);
  const seg = await r.json();
  if(!seg || !seg.track || seg.type === 'error'){
    console.warn('playNext: invalid segment', seg && seg.type, 'retry', retry);
    if(retry < 2){
      setTimeout(()=>playNext(true, retry+1), 300);
      return;
    }
    return;
  }
  const t = seg.track;
  const offset = seg.offset || 0;
  const vol = parseFloat(document.getElementById('volume').value||'0.8');
  active.src = streamUrl(t.url);
  active.load();
  active.volume=vol;
  // Register handlers BEFORE play()
  let endedHandled = false;
  active.onended = ()=>{
    if(endedHandled) return;
    endedHandled = true;
    if(!isPlaying) return;
    // If a DJ outro is still playing, wait for it to finish
    if(currentDJAudio && !currentDJAudio.ended && !currentDJAudio.paused){
      let outroDone = false;
      const finish = ()=>{
        if(outroDone) return;
        outroDone = true;
        currentDJAudio.onended = null;
        currentDJAudio.onerror = null;
        currentDJAudio.onpause = null;
        currentDJAudio=null;
        if(isPlaying) playNext(true);
      };
      const maxWait = setTimeout(finish, 8000);
      currentDJAudio.onended = finish;
      currentDJAudio.onerror = finish;
      currentDJAudio.onpause = finish;
      return;
    }
    if(isPlaying) playNext(true);
  };
  active.onerror = ()=>{
    if(!isPlaying) return;
    setTimeout(()=>playNext(true), 300);
  };
  const pr = active.play();
  if(pr){
    pr.catch(e=>{
      console.error('play failed', e);
      if(e.name === 'NotAllowedError'){
        isPlaying = false;
        updateWheelCenter();
        updateNowPlayingStrip();
        updateDocumentTitle();
        return;
      }
      setTimeout(()=>{ if(isPlaying) playNext(true); }, 500);
    });
  }
  active.onloadedmetadata = () => {
    if(seg.type==='legacy' && !seekbarEnabled && isFinite(active.duration) && active.duration > 0){
      active.currentTime = Math.floor(Date.now()/1000) % active.duration;
    } else if(offset > 0.5 && isFinite(active.duration) && active.duration > 0){
      active.currentTime = Math.min(offset, Math.max(0, active.duration - 0.1));
    }
  };
  if(active.readyState >= 1 && offset > 0.5 && isFinite(active.duration) && active.duration > 0){
    active.currentTime = Math.min(offset, Math.max(0, active.duration - 0.1));
  }
  isPlaying=true;
  currentTrackTitle=t.title||'';
  currentTrackObj = t;
  const ch = channels.find(c=>c.id===currentChannel);
  currentTrackArtist = (!t.artist || t.artist === 'Unknown') ? (t.station || (ch ? ch.name : '')) : t.artist;
  currentTrackLine='';
  currentSegType=seg.type; currentSegState=seg.state;
  if(ch && ch.logo){
    const wrap=document.getElementById('stripLogoWrap');
    wrap.innerHTML='';
    const img=document.createElement('img');
    img.src=ch.logo.startsWith('/') ? ch.logo : '/stream/'+ch.pack+'/'+ch.logo;
    img.style.width='100%'; img.style.height='100%'; img.style.objectFit='contain';
    wrap.appendChild(img);
  } else if(ch){
    const wrap=document.getElementById('stripLogoWrap');
    wrap.innerHTML='';
    wrap.appendChild(logoBadge(ch));
  }
  updateWheelCenter();
  updateNowPlayingStrip();
  updateDocumentTitle();
  if(seg.upcoming && seg.upcoming.length){
    preloadSegment(seg.upcoming[0].url);
  }
  if('mediaSession' in navigator){
    navigator.mediaSession.metadata=new MediaMetadata({title:t.title,artist:t.artist,album:currentChannel});
    navigator.mediaSession.setActionHandler('play',()=>togglePlay());
    navigator.mediaSession.setActionHandler('pause',()=>togglePlay());
    navigator.mediaSession.setActionHandler('nexttrack',()=>playNext(true));
  }
  currentDJPoints=[];
  const djCut = offset > 0.5 ? offset : -1;
  if(seg.djIntro) seg.djIntro.forEach(dj=>{ dj.triggered=false; if(dj.start >= djCut) currentDJPoints.push({dj, type:'intro'}); });
  if(seg.djOutro) seg.djOutro.forEach(dj=>{ dj.triggered=false; if(dj.start >= djCut) currentDJPoints.push({dj, type:'outro'}); });
  active.ontimeupdate = ()=>{
    if(!isPlaying) return;
    currentDJPoints.forEach(pt=>{
      if(pt.dj.triggered) return;
      if(active.currentTime >= pt.dj.start){
        pt.dj.triggered=true;
        playDJSequential(pt.dj.keys, t.pack, vol);
      }
    });
    // stop DJ audio when its end window is exceeded, but NOT if the song is about to end
    if(currentDJAudio){
      const pt = currentDJPoints.find(p=>p.dj.triggered && !p.dj.finished);
      if(pt && pt.dj.end && pt.dj.end > pt.dj.start && active.currentTime >= pt.dj.end){
        // If the main song is nearly done, let the outro play out instead of cutting it
        if(pt.type === 'outro' && isFinite(active.duration) && active.duration - active.currentTime < 1.5){
          return;
        }
        pt.dj.finished=true;
        try{currentDJAudio.pause();currentDJAudio.src='';}catch(e){}
        currentDJAudio=null;
        active.volume=vol;
      }
    }
    updateProgressUI();
  };
  if(seg.type==='voice' && seg.jingles && seg.jingles.length){
    const ctx=new (window.AudioContext||window.webkitAudioContext)();
    fetch(streamUrl(t.url)).then(r=>r.arrayBuffer()).then(buf=>ctx.decodeAudioData(buf)).then(audioBuf=>{
      const data=audioBuf.getChannelData(0);
      const sr=audioBuf.sampleRate;
      const windowSize=Math.floor(sr*0.5);
      let hasQuiet=false;
      for(let i=0;i<data.length;i+=windowSize){
        let sum=0; const end=Math.min(i+windowSize,data.length);
        for(let j=i;j<end;j++) sum+=data[j]*data[j];
        const rms=Math.sqrt(sum/(end-i));
        if(rms<0.01){ hasQuiet=true; break; }
      }
      if(hasQuiet){
        seg.jingles.forEach(j=>{
          const a=new Audio(streamUrl(j.url||('/stream/'+t.pack+'/'+j.key)));
          a.volume=vol*0.2512;
          a.loop=true;
          a.play().catch(()=>{});
          activeExtras.push(a);
        });
      }
    }).catch(()=>{});
  }
}

function playDJSequential(keys, pack, vol){
  if(!keys || !keys.length) return;
  if(currentDJAudio){ try{currentDJAudio.pause();currentDJAudio.src='';}catch(e){} currentDJAudio=null; }
  const key = keys[Math.floor(Math.random()*keys.length)];
  active.volume = parseFloat(document.getElementById('volume').value||'0.8')*0.25;
  const a=new Audio(streamUrl('/stream/'+pack+'/'+key));
  a.volume=vol*0.9;
  currentDJAudio=a;
  activeExtras.push(a);
  let ended=false;
  a.onended=()=>{ ended=true; currentDJAudio=null; active.volume=parseFloat(document.getElementById('volume').value||'0.8'); };
  a.onerror=()=>{ ended=true; currentDJAudio=null; active.volume=parseFloat(document.getElementById('volume').value||'0.8'); };
  a.play().catch(()=>{ ended=true; currentDJAudio=null; active.volume=parseFloat(document.getElementById('volume').value||'0.8'); });
  return a;
}

function togglePlay(){
  if(!currentChannel){
    if(channels.length > 0){ selectChannel(channels[0].id); return; }
    return;
  }
  if(isPlaying){ a1.pause(); a2.pause(); stopExtras(); isPlaying=false; }
  else { active.play(); isPlaying=true; }
  updateWheelCenter();
  updateDocumentTitle();
}

function toggleMute(){
  const v=parseFloat(document.getElementById('volume').value||'0.8');
  setVol(v===0 ? 0.8 : 0);
}

function updateProgressUI(){
  const bar=document.getElementById('stripProgress');
  const centerBar=document.getElementById('centerProgress');
  if(active.duration){
    const pct=(active.currentTime/active.duration)*100;
    if(bar){ bar.innerHTML='<div style="width:'+pct+'%"></div>'; }
    if(centerBar){ centerBar.innerHTML='<div style="width:'+pct+'%"></div>'; }
  }
}
setInterval(()=>{
  if(!seekUpdating && active.duration){
    updateProgressUI();
  }
},500);

function updateNowPlayingStrip(){
  const strip=document.getElementById('nowPlayingStrip');
  if(currentChannel){ strip.classList.remove('hidden'); } else { strip.classList.add('hidden'); }
  const label=document.getElementById('stripLabel');
  const title=document.getElementById('stripTitle');
  const artist=document.getElementById('stripArtist');
  if(label){ label.textContent = currentSegType==='legacy' && !seekbarEnabled ? 'Live' : 'Now playing'; }
  if(title){ title.textContent = currentTrackTitle || ''; }
  if(artist){ artist.textContent = currentTrackArtist || ''; }
  const ch = currentChannel? channels.find(c=>c.id===currentChannel) : null;
  const sb=document.getElementById('stripBadge');
  if(sb){
    const badgeText = [currentTrackObj && currentTrackObj.game || (ch && ch.game), currentTrackObj && currentTrackObj.genre || (ch && ch.genre), (currentTrackObj && currentTrackObj.station && currentTrackObj.station !== (ch && ch.name)) ? ('via ' + currentTrackObj.station) : ''].filter(Boolean).join(' · ');
    sb.textContent = badgeText;
  }
  const notice=document.getElementById('stripNotice');
  if(notice) notice.textContent='';
}

function closeDrawer(id){
  document.getElementById(id).classList.add('translate-x-full');
  document.getElementById('drawerOverlay').classList.add('hidden');
}
document.getElementById('drawerOverlay').addEventListener('click',()=>{
  closeDrawer('settingsDrawer');
  closeDrawer('tracklistDrawer');
});
document.getElementById('closeSettings').addEventListener('click',()=>closeDrawer('settingsDrawer'));
document.getElementById('closeTracklist').addEventListener('click',()=>closeDrawer('tracklistDrawer'));

const openSettingsBtn=document.getElementById('openSettings');
if(openSettingsBtn) openSettingsBtn.addEventListener('click',()=>{
  document.getElementById('settingsDrawer').classList.remove('translate-x-full');
  document.getElementById('drawerOverlay').classList.remove('hidden');
});

document.getElementById('sleepTimerBtn').addEventListener('click',()=>{
  const mins = prompt('Sleep timer (minutes):','30');
  if(!mins) return;
  if(sleepTimer) clearTimeout(sleepTimer);
  sleepTimer = setTimeout(()=>{ a1.pause(); a2.pause(); stopExtras(); isPlaying=false; updateWheelCenter(); alert('Sleep timer ended'); }, parseInt(mins)*60000);
});
document.getElementById('alarmBtn').addEventListener('click',()=>{
  const time = prompt('Alarm time (HH:MM):');
  if(!time) return;
  const [h,m]=time.split(':').map(Number);
  const now=new Date();
  const target=new Date(); target.setHours(h,m,0,0);
  if(target<=now) target.setDate(target.getDate()+1);
  const delay=target-now;
  setTimeout(()=>{ if(currentChannel){ playNext(true); alert('Alarm!'); } }, delay);
});

const seekbar=document.getElementById('seekbar');
if(seekbar){
  seekbar.addEventListener('input',()=>{ if(seekbar.disabled) return; seekUpdating=true; active.currentTime=active.duration*(seekbar.value/100); });
  seekbar.addEventListener('change',()=>{ seekUpdating=false; });
}

document.getElementById('adsBtn').addEventListener('click',()=>{
  const body={ads:{enabled:!adsOn}};
  fetch('/api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  adsOn=!adsOn;
  updateWheelCenter();
});
document.getElementById('adsOn').addEventListener('click',()=>{ adsOn=true; updateAdsToggle(); });
document.getElementById('adsOff').addEventListener('click',()=>{ adsOn=false; updateAdsToggle(); });
function updateAdsToggle(){
  const onBtn=document.getElementById('adsOn'); const offBtn=document.getElementById('adsOff');
  if(onBtn){ onBtn.classList.toggle('active', adsOn); }
  if(offBtn){ offBtn.classList.toggle('active', !adsOn); }
  const body={ads:{enabled:adsOn}};
  fetch('/api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
}

document.getElementById('classicUiBtn').addEventListener('click',()=>{
  location.href='/classic';
});

document.getElementById('stripPlayPause').addEventListener('click',togglePlay);
document.getElementById('stripNext').addEventListener('click',()=>{ stopExtras(); playNext(true); });
document.getElementById('stripFav').addEventListener('click',()=>{
  if(!currentChannel) return;
  if(favorites.includes(currentChannel)) favorites=favorites.filter(x=>x!==currentChannel);
  else favorites.push(currentChannel);
  localStorage.setItem('awc_favs',JSON.stringify(favorites));
  updateWheelCenter();
  updateNowPlayingStrip();
});

document.addEventListener('keydown',e=>{
  if(e.target.tagName==='INPUT'||e.target.tagName==='SELECT') return;
  if(e.code==='Space'){ e.preventDefault(); togglePlay(); }
  else if(e.code==='ArrowRight'){ stopExtras(); playNext(true); }
  else if(e.code==='ArrowUp'){ setVol(Math.min(1,(active.volume||0)+0.05)); }
  else if(e.code==='ArrowDown'){ setVol(Math.max(0,(active.volume||0)-0.05)); }
});

window.addEventListener('resize', renderStations);

// ---- Song search & user playlists ----
const LS_PLAYLISTS = 'awc_user_playlists';
let currentPlaylistId = null;
let radioMode = false;
let activePlaylistTracks = null;
let activePlaylistIndex = 0;
let userPlaylists = JSON.parse(localStorage.getItem(LS_PLAYLISTS)||'{}');
function savePlaylists(){ localStorage.setItem(LS_PLAYLISTS, JSON.stringify(userPlaylists)); }
function songItemHtml(s){
  return '<div class="song-hit">'
    + '<div class="song-meta">'
    + '<span class="song-title">'+(s.title||'')+'</span>'
    + '<span class="song-artist">'+(s.artist||'')+'</span>'
    + '<span class="song-station">'+(s.station||'')+'</span>'
    + '<span class="song-game">'+(s.game||'')+'</span>'
    + '<span class="song-dur">'+(Math.round(s.dur/60)+':'+String(Math.round(s.dur%60)).padStart(2,'0'))+'</span>'
    + '</div>'
    + '<button class="song-add" data-key="'+s.key+'" data-url="'+s.url+'" data-title="'+s.title+'" data-artist="'+s.artist+'">+</button>'
    + '</div>';
}
function renderSearchResults(results){
  const el = document.getElementById('songSearchResults');
  if(!el) return;
  if(results.length===0){ el.innerHTML='<div class="song-empty">No results</div>'; return; }
  el.innerHTML = results.slice(0,50).map(songItemHtml).join('');
  el.querySelectorAll('.song-add').forEach(b=>{
    b.addEventListener('click',()=>{
      const key = b.dataset.key, url = b.dataset.url;
      const title = b.dataset.title, artist = b.dataset.artist;
      if(!currentPlaylistId){
        const name = prompt('Playlist name:') || 'My Playlist';
        currentPlaylistId = 'pl_' + Date.now();
        userPlaylists[currentPlaylistId] = {name, tracks:[], radioMode:false};
      }
      if(!userPlaylists[currentPlaylistId]) return;
      const t = { key, url, title, artist };
      if(!userPlaylists[currentPlaylistId].tracks.some(x=>x.key===key)){
        userPlaylists[currentPlaylistId].tracks.push(t);
        savePlaylists();
        renderUserPlaylists();
      }
    });
  });
}
function renderUserPlaylists(){
  const el = document.getElementById('userPlaylists');
  if(!el) return;
  const ids = Object.keys(userPlaylists);
  if(ids.length===0){
    el.innerHTML = '<div class="pl-empty">No playlists yet. Search songs and click + to add.</div>';
    return;
  }
  let html = '<div class="pl-toolbar">'
    + '<button id="plNewBtn">New Playlist</button>'
    + '<button id="plExportBtn">Export JSON</button>'
    + '<button id="plImportBtn">Import JSON</button>'
    + '<input id="plImportFile" type="file" accept="application/json" hidden>'
    + '</div>';
  ids.forEach(id=>{
    const pl = userPlaylists[id];
    const tracks = pl.tracks||[];
    html += '<div class="pl-item" data-pl="'+id+'">'
      + '<div class="pl-header">'
      + '<span class="pl-name" contenteditable="true">'+(pl.name||'Playlist')+'</span>'
      + '<span class="pl-count">'+(tracks.length)+' songs</span>'
      + '<button class="pl-play">Play</button>'
      + '<button class="pl-shuffle">Shuffle</button>'
      + '<button class="pl-radiomode">'+(pl.radioMode?'Radio ON':'Radio OFF')+'</button>'
      + '<button class="pl-rename">Rename</button>'
      + '<button class="pl-delete">Delete</button>'
      + '</div>'
      + '<div class="pl-tracks">'
      + tracks.map((t,i)=>'<div class="pl-track" data-i="'+i+'"><span class="pl-num">'+(i+1)+'</span><span class="pl-t">'+(t.title||t.key)+'</span><button class="pl-remove" data-i="'+i+'">X</button></div>').join('')
      + '</div>'
      + '</div>';
  });
  el.innerHTML = html;

  document.getElementById('plNewBtn').addEventListener('click',()=>{
    const name = prompt('Playlist name:'); if(!name) return;
    const id = 'pl_'+Date.now();
    userPlaylists[id] = {name, tracks:[], radioMode:false};
    savePlaylists(); renderUserPlaylists();
  });
  document.getElementById('plExportBtn').addEventListener('click',()=>{
    const blob = new Blob([JSON.stringify(userPlaylists, null, 2)], {type:'application/json'});
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = 'awc_playlists.json';
    a.click();
    URL.revokeObjectURL(a.href);
  });
  document.getElementById('plImportBtn').addEventListener('click',()=>{
    const f = document.getElementById('plImportFile');
    f.click();
  });
  document.getElementById('plImportFile').addEventListener('change',(e)=>{
    const file = e.target.files[0]; if(!file) return;
    const rd = new FileReader();
    rd.onload = ()=>{
      try{
        const data = JSON.parse(rd.result);
        if(data && typeof data==='object'){
          Object.assign(userPlaylists, data);
          savePlaylists(); renderUserPlaylists();
        }
      }catch(err){ alert('Invalid playlist file'); }
    };
    rd.readAsText(file);
    f.value='';
  });
  el.querySelectorAll('.pl-item').forEach(item=>{
    const id = item.dataset.pl;
    const pl = userPlaylists[id];
    if(!pl) return;
    item.querySelector('.pl-name').addEventListener('input',(e)=>{ pl.name = e.target.textContent; savePlaylists(); });
    item.querySelector('.pl-rename').addEventListener('click',()=>{ const n=prompt('Name:', pl.name); if(n){pl.name=n; savePlaylists(); renderUserPlaylists();} });
    item.querySelector('.pl-delete').addEventListener('click',()=>{ delete userPlaylists[id]; savePlaylists(); renderUserPlaylists(); });
    item.querySelector('.pl-play').addEventListener('click',()=>playPlaylist(id, false));
    item.querySelector('.pl-shuffle').addEventListener('click',()=>playPlaylist(id, true));
    item.querySelector('.pl-radiomode').addEventListener('click',()=>{ pl.radioMode = !pl.radioMode; savePlaylists(); renderUserPlaylists(); });
    item.querySelectorAll('.pl-track').forEach(tk=>{
      tk.addEventListener('click',()=>playPlaylist(id, false));
    });
    item.querySelectorAll('.pl-remove').forEach(b=>{
      b.addEventListener('click',(e)=>{ e.stopPropagation();
        pl.tracks.splice(parseInt(b.dataset.i),1);
        savePlaylists(); renderUserPlaylists();
      });
    });
  });
}
function playPlaylist(id, shuffle){
  const pl = userPlaylists[id];
  if(!pl || !pl.tracks.length) return;
  let tracks = pl.tracks.slice();
  if(shuffle) tracks = tracks.sort(()=>Math.random()-0.5);
  activePlaylistTracks = tracks;
  activePlaylistIndex = 0;
  currentPlaylistId = id;
  currentChannel = tracks[0].url;
  document.getElementById('centerName').textContent = pl.name;
  document.getElementById('centerDesc').textContent = 'Playlist - ' + (tracks[0].title||tracks[0].key);
  document.getElementById('centerTrack').textContent = '';
  currentTrackTitle = tracks[0].title || tracks[0].key;
  currentTrackArtist = pl.name;
  currentTrackLine = '';
  active.src = streamUrl(tracks[0].url);
  active.load();
  isPlaying = true;
  updateWheelCenter();
  updateNowPlayingStrip();
  active.onended = ()=>{ playPlaylistNext(); };
}
function playPlaylistNext(){
  if(!activePlaylistTracks || !activePlaylistTracks.length) return;
  activePlaylistIndex++;
  if(activePlaylistIndex >= activePlaylistTracks.length){
    activePlaylistTracks = null;
    isPlaying = false;
    updateWheelCenter();
    updateNowPlayingStrip();
    return;
  }
  const t = activePlaylistTracks[activePlaylistIndex];
  currentTrackTitle = t.title || t.key;
  currentTrackArtist = userPlaylists[currentPlaylistId]?.name || '';
  currentTrackLine = '';
  active.src = streamUrl(t.url);
  active.load();
  updateWheelCenter();
  updateNowPlayingStrip();
}

async function searchSongs(q){
  const r = await fetch('/api/songs?q='+encodeURIComponent(q));
  return await r.json();
}
document.addEventListener('DOMContentLoaded',()=>{
  const inp = document.getElementById('songSearchInput');
  const btn = document.getElementById('songSearchBtn');
  if(btn) btn.addEventListener('click', async ()=>{
    const q = inp.value.trim();
    if(!q) return;
    const res = await searchSongs(q);
    renderSearchResults(res);
  });
  if(inp) inp.addEventListener('keydown', async (e)=>{
    if(e.key==='Enter'){ btn && btn.click(); }
  });
  renderUserPlaylists();
});

(async()=>{ await loadChannels(); await loadSettings(); initAutoQuality(); applyView(); })();
const WP_BUNDLE_URL = '/webamp.bundle.min.js';
const WP_ACTIVE_KEY = 'awc_wp_active';
let wpWebamp = null;
let wpLoadPromise = null;
let currentMode = 'radio';
let wpLastRadioChannel = null;
let wpActivePlaylistId = null;
let wpControlsInstalled = false;
let wpResizeObserver = null;
let wpDocumentInterceptionInstalled = false;

function wpConvertTrack(t){
  return { url: streamUrl(t.url), metaData: { artist: t.artist || t.station || '', title: t.title || t.key || '' } };
}
function wpTracksForPlaylist(id){
  const pl = userPlaylists[id];
  if (!pl || !pl.tracks) return [];
  return pl.tracks.map(wpConvertTrack);
}
function wpTrackToStorage(t){
  if (!t || !t.url) return null;
  const md = t.metaData || {};
  return {
    key: t.key || t.id || t.url,
    url: t.url,
    title: md.title || t.title || '',
    artist: md.artist || t.artist || ''
  };
}
function wpSignature(tracks){
  return JSON.stringify((tracks || []).map(t => [t.url, t.title || '', t.artist || '']));
}
function wpEnsureBundle(){
  if (window.Webamp) return Promise.resolve();
  if (wpLoadPromise) return wpLoadPromise;
  wpLoadPromise = new Promise((resolve, reject) => {
    const s = document.createElement('script');
    s.src = WP_BUNDLE_URL;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error('Webamp bundle load failed'));
    document.head.appendChild(s);
  });
  return wpLoadPromise;
}
function wpEsc(s){
  return String(s == null ? '' : s).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}
function wpSaveActive(){
  try { localStorage.setItem(WP_ACTIVE_KEY, wpActivePlaylistId || ''); } catch(e){}
}
function wpEnsureActivePlaylist(){
  if (wpActivePlaylistId && userPlaylists[wpActivePlaylistId]) return wpActivePlaylistId;
  const ids = Object.keys(userPlaylists);
  if (ids.length) {
    wpActivePlaylistId = ids[0];
    wpSaveActive();
    return wpActivePlaylistId;
  }
  const id = 'wp_' + Date.now();
  userPlaylists[id] = { name: 'My Playlist', tracks: [], radioMode: false };
  savePlaylists();
  wpActivePlaylistId = id;
  wpSaveActive();
  return id;
}
function wpSyncFromWebamp(){
  if (!wpWebamp) return;
  try {
    const mapped = (wpWebamp.getPlaylistTracks() || []).map(wpTrackToStorage).filter(Boolean);
    const pid = wpActivePlaylistId;
    if (!pid || !userPlaylists[pid]) return;
    const stored = userPlaylists[pid].tracks || [];
    if (mapped.length === 0 && stored.length > 0) return;
    if (wpSignature(mapped) === wpSignature(stored)) return;
    userPlaylists[pid].tracks = mapped;
    savePlaylists();
  } catch(e){}
}
function wpSubscribeStore(){
  if (!wpWebamp || !wpWebamp.store || typeof wpWebamp.store.subscribe !== 'function') return;
  wpWebamp.store.subscribe(() => wpSyncFromWebamp());
}
function wpActionFromTarget(target){
  if (!(target instanceof Element)) return null;
  if (target.closest('#playlist-add-menu, #add-button, .add-button')) return 'add';
  if (target.closest('#playlist-remove-menu, #remove-button, #rem-button')) return 'remove';
  if (target.closest('#playlist-misc-menu, #misc-button')) return 'misc';
  if (target.closest('#playlist-list-menu, #list-button, #playlist-list-button, #list-opts, #playlist-button')) return 'list';
  return null;
}
function wpUpdatePageHeight(scale, topOffset, extraPad = 200){
  const pl = document.getElementById('playlist-window');
  const plBottom = pl ? (pl.getBoundingClientRect().bottom + window.scrollY) : (topOffset + 490 * scale);
  const targetH = Math.max(Math.ceil(plBottom + extraPad), window.innerHeight);
  const mp3View = document.getElementById('mp3View');
  if (mp3View && currentMode === 'mp3') mp3View.style.minHeight = targetH + 'px';
  if (document.body && currentMode === 'mp3') document.body.style.minHeight = targetH + 'px';
}
function wpScaleWebamp(){
  const availW = document.documentElement.clientWidth || window.innerWidth;
  const hdr = document.querySelector('header, #topBar, .topbar');
  const topOffset = Math.max(52, Math.round((hdr ? hdr.getBoundingClientRect().bottom : 56) + window.scrollY + 12));
  const scale = availW < 600 ? Math.max((availW - 16) / 275, 0.8) : 1;
  const leftPx = Math.max(8, Math.round((availW - 275 * scale) / 2));
  const pos = 'absolute';
  const host = document.getElementById('webampHost');
  const w = document.getElementById('webamp');
  [host, w].forEach(el => {
    if (!el) return;
    el.style.setProperty('position', pos, 'important');
    el.style.setProperty('left', leftPx + 'px', 'important');
    el.style.setProperty('top', topOffset + 'px', 'important');
    el.style.setProperty('width', '275px', 'important');
    el.style.setProperty('transform-origin', 'top left', 'important');
    el.style.setProperty('transform', 'scale(' + scale + ')', 'important');
  });
  wpUpdatePageHeight(scale, topOffset);
  const pl = document.getElementById('playlist-window');
  if (pl) {
    pl.style.setProperty('width', '275px', 'important');
    if (window.ResizeObserver && !pl.dataset.wpResized) {
      pl.dataset.wpResized = '1';
      new ResizeObserver(() => {
        pl.style.setProperty('width', '275px', 'important');
        const curHdr = document.querySelector('header, #topBar, .topbar');
        const curTopOffset = Math.max(52, Math.round((curHdr ? curHdr.getBoundingClientRect().bottom : 56) + window.scrollY + 12));
        wpUpdatePageHeight(scale, curTopOffset);
      }).observe(pl);
    }
  }
  if (window.ResizeObserver && host && !host.dataset.wpResized) {
    host.dataset.wpResized = '1';
    new ResizeObserver(() => {
      const curHdr = document.querySelector('header, #topBar, .topbar');
      const curTopOffset = Math.max(52, Math.round((curHdr ? curHdr.getBoundingClientRect().bottom : 56) + window.scrollY + 12));
      wpUpdatePageHeight(scale, curTopOffset);
    }).observe(host);
  }
}
function wpInstallDocumentInterception(){
  if (wpDocumentInterceptionInstalled) return;
  wpDocumentInterceptionInstalled = true;
  let wpJustHandled = false;
  const pressHandler = (e) => {
    if (currentMode !== 'mp3') return;
    const t = e.target;
    if (!(t instanceof Element)) return;
    if (!t.closest('#webamp, #webampHost')) return;
    if (t.closest('#title-bar, #playlist-top-tile, #equalizer-title-bar, .title-bar')) {
      e.stopPropagation();
      return;
    }
    if (t.closest('#playlist-add-menu, #add-button, .add-button') || (t.tagName === 'INPUT' && t.type === 'file')) {
      e.preventDefault();
      e.stopPropagation();
      e.stopImmediatePropagation();
      wpJustHandled = true;
      setTimeout(() => { wpJustHandled = false; }, 60);
      wpOpenSearchModal();
      return;
    }
    if (t.closest('#playlist-list-menu, #list-button')) {
      e.preventDefault();
      e.stopPropagation();
      e.stopImmediatePropagation();
      wpJustHandled = true;
      setTimeout(() => { wpJustHandled = false; }, 60);
      wpOpenPlaylistModal();
      return;
    }
    if (t.closest('#playlist-misc-menu, #misc-button')) {
      e.preventDefault();
      e.stopPropagation();
      e.stopImmediatePropagation();
      wpJustHandled = true;
      setTimeout(() => { wpJustHandled = false; }, 60);
      wpOpenClearModal();
      return;
    }
    if (t.closest('#playlist-resize-target, .playlist-resize-target')) {
      e.preventDefault();
      e.stopPropagation();
      e.stopImmediatePropagation();
      wpUpdatePageHeight(1, 70, 500);
      return;
    }
    if (t.closest('#playlist-remove-menu, #remove-button')) {
      e.preventDefault();
      e.stopPropagation();
      e.stopImmediatePropagation();
      wpJustHandled = true;
      setTimeout(() => { wpJustHandled = false; }, 60);
      wpOpenRemoveModal();
      return;
    }
  };
  const clickHandler = (e) => {
    if (wpJustHandled) return;
    if (currentMode !== 'mp3') return;
    const t = e.target;
    if (!(t instanceof Element)) return;
    if (!t.closest('#webamp, #webampHost')) return;
    const action = wpActionFromTarget(t);
    if (!action) return;
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
    wpJustHandled = true;
    setTimeout(() => { wpJustHandled = false; }, 60);
    if (action === 'add') wpOpenSearchModal();
    else if (action === 'list') wpOpenPlaylistModal();
    else if (action === 'misc') wpOpenClearModal();
    else if (action === 'remove') wpOpenRemoveModal();
  };
  document.addEventListener('mousedown', pressHandler, true);
  document.addEventListener('pointerdown', pressHandler, true);
  document.addEventListener('touchstart', pressHandler, true);
  document.addEventListener('click', clickHandler, true);
}
function wpInstallWebampControls(){
  const host = document.getElementById('webampHost');
  if (!host || wpControlsInstalled) return;
  wpControlsInstalled = true;
  const child = host.firstElementChild;
  host.style.position = 'fixed';
  host.style.left = '50%';
  host.style.transformOrigin = 'top center';
  host.style.zIndex = '60';
  host.style.width = '275px';
  host.style.display = currentMode === 'mp3' ? 'block' : 'none';
  if (child) {
    child.style.position = 'absolute';
    child.style.top = '0';
    child.style.left = '0';
    child.style.width = '100%';
  }
  wpScaleWebamp();

  if (typeof wpWebamp.onClose === 'function') {
    wpWebamp.onClose(() => { if (currentMode === 'mp3') wpWebamp.reopen(); });
  }

  wpInstallDocumentInterception();

  if (window.ResizeObserver) {
    wpResizeObserver = new ResizeObserver(() => wpScaleWebamp());
    wpResizeObserver.observe(host);
    if (child) wpResizeObserver.observe(child);
  }
  window.addEventListener('resize', wpScaleWebamp);
}
async function wpEnsureInit(){
  if (wpWebamp) return wpWebamp;
  await wpEnsureBundle();
  const initial = wpTracksForPlaylist(wpActivePlaylistId);
  wpWebamp = new Webamp({ initialTracks: initial, zIndex: 50 });
  if (typeof wpWebamp.onClose === 'function') {
    wpWebamp.onClose(() => { if (currentMode === 'mp3') wpWebamp.reopen(); });
  }
  let host = document.getElementById('webampHost');
  if (!host) {
    host = document.createElement('div');
    host.id = 'webampHost';
    document.body.appendChild(host);
  }
  await wpWebamp.renderWhenReady(host);
  for (let i = 0; i < 40 && !(host && host.childNodes.length > 0); i++) {
    host = document.getElementById('webampHost');
    await new Promise(r => requestAnimationFrame(r));
  }
  wpInstallWebampControls();
  wpInstallDocumentInterception();
  wpSubscribeStore();
  wpSyncFromWebamp();
  wpUpdateModeUI();
  return wpWebamp;
}
function wpInitUI(){
  try {
    const aid = localStorage.getItem(WP_ACTIVE_KEY);
    if (aid && userPlaylists[aid]) wpActivePlaylistId = aid;
  } catch(e){}
  if (!wpActivePlaylistId) {
    const ids = Object.keys(userPlaylists);
    if (ids.length) wpActivePlaylistId = ids[0];
  }
  const sc = document.getElementById('wpSearchClose');
  if (sc) sc.addEventListener('click', wpCloseSearchModal);
  const si = document.getElementById('wpSearchInput');
  if (si) si.addEventListener('keydown', async (e) => {
    if (e.key === 'Enter') {
      const q = si.value.trim();
      if (q) wpDoSearch(q);
    }
  });
  const sg = document.getElementById('wpSearchGo');
  if (sg) sg.addEventListener('click', async () => {
    const q = si ? si.value.trim() : '';
    if (q) wpDoSearch(q);
  });
  const dc = document.getElementById('wpDialogClose');
  if (dc) dc.addEventListener('click', wpCloseDialog);
  const d = document.getElementById('wpDialog');
  if (d) d.addEventListener('mousedown', (e) => { if (e.target === d) wpCloseDialog(); });
  const sm = document.getElementById('wpSearchModal');
  if (sm) sm.addEventListener('mousedown', (e) => { if (e.target === sm) wpCloseSearchModal(); });
}
function wpOpenSearchModal(){
  const d = document.getElementById('wpDialog');
  if (d) d.classList.add('hidden');
  const m = document.getElementById('wpSearchModal');
  if (!m) return;
  m.classList.remove('hidden');
  const inp = document.getElementById('wpSearchInput');
  if (inp) { inp.value = ''; inp.focus(); }
  const r = document.getElementById('wpSearchResults');
  if (r) r.innerHTML = '';
}
function wpCloseSearchModal(){
  const m = document.getElementById('wpSearchModal');
  if (m) m.classList.add('hidden');
}
function wpCloseDialog(){
  const d = document.getElementById('wpDialog');
  if (d) d.classList.add('hidden');
}
async function wpDoSearch(q){
  const el = document.getElementById('wpSearchResults');
  if (!el) return;
  if (!q) { el.innerHTML = ''; return; }
  let res = [];
  try { res = await searchSongs(q); } catch(e){ res = []; }
  if (!res || res.length === 0) { el.innerHTML = '<div class="wp-empty">No results</div>'; return; }
  el.innerHTML = res.slice(0, 50).map(s => {
    const dur = Math.round(s.dur / 60) + ':' + String(Math.round(s.dur % 60)).padStart(2, '0');
    return '<div class="wp-hit">'
      + '<div class="wp-meta"><span class="wp-title">' + wpEsc(s.title) + '</span>'
      + '<span class="wp-sub">' + wpEsc(s.artist) + ' \u00b7 ' + wpEsc(s.station) + ' \u00b7 ' + wpEsc(s.game) + ' \u00b7 ' + dur + '</span></div>'
      + '<button class="wp-add" data-url="' + wpEsc(s.url) + '" data-key="' + wpEsc(s.key) + '" data-title="' + wpEsc(s.title) + '" data-artist="' + wpEsc(s.artist || '') + '" data-station="' + wpEsc(s.station || '') + '">+</button>'
      + '</div>';
  }).join('');
  el.querySelectorAll('.wp-add').forEach(b => {
    b.addEventListener('click', () => {
      wpAddTrack({
        key: b.dataset.key,
        url: b.dataset.url,
        title: b.dataset.title,
        artist: b.dataset.artist || b.dataset.station
      });
    });
  });
}
function wpAddTrack(t){
  if (!t || !t.url) return;
  const pid = wpEnsureActivePlaylist();
  if (!pid || !userPlaylists[pid]) return;
  const pl = userPlaylists[pid];
  const inLocal = pl.tracks.some(x => (t.key && x.key === t.key) || x.url === t.url);
  if (!inLocal) {
    pl.tracks.push({ key: t.key || t.url, url: t.url, title: t.title || '', artist: t.artist || '' });
    savePlaylists();
  }
  if (wpWebamp) {
    const inWebamp = (wpWebamp.getPlaylistTracks() || []).some(x => x.url === t.url);
    if (!inWebamp) {
      try {
        wpWebamp.appendTracks([{ url: t.url, metaData: { artist: t.artist || '', title: t.title || '' } }]);
      } catch(e){}
      if (!(wpWebamp.getPlaylistTracks() || []).some(x => x.url === t.url)) return;
    }
    wpSyncFromWebamp();
  }
}
function wpApplyActivePlaylist(id){
  if (!userPlaylists[id]) return;
  wpActivePlaylistId = id;
  wpSaveActive();
  if (wpWebamp) {
    try { wpWebamp.setTracksToPlay(wpTracksForPlaylist(id)); } catch(e){}
    wpStopWebamp();
    wpSyncFromWebamp();
  }
}
function wpNewPlaylist(){
  const name = window.prompt('Playlist name:');
  if (!name) return;
  const id = 'wp_' + Date.now();
  userPlaylists[id] = { name, tracks: [], radioMode: false };
  savePlaylists();
  wpActivePlaylistId = id;
  wpSaveActive();
  if (wpWebamp) {
    try { wpWebamp.setTracksToPlay([]); } catch(e){}
    wpStopWebamp();
    wpSyncFromWebamp();
  }
  const d = document.getElementById('wpDialog');
  if (d && !d.classList.contains('hidden')) wpOpenPlaylistModal();
}
function wpDeletePlaylist(id){
  if (!userPlaylists[id]) return;
  delete userPlaylists[id];
  savePlaylists();
  if (wpActivePlaylistId === id) {
    const ids = Object.keys(userPlaylists);
    if (ids.length) {
      wpActivePlaylistId = ids[0];
      wpSaveActive();
      if (wpWebamp) {
        try { wpWebamp.setTracksToPlay(wpTracksForPlaylist(wpActivePlaylistId)); } catch(e){}
        wpStopWebamp();
        wpSyncFromWebamp();
      }
    } else {
      const nid = 'wp_' + Date.now();
      userPlaylists[nid] = { name: 'My Playlist', tracks: [], radioMode: false };
      savePlaylists();
      wpActivePlaylistId = nid;
      wpSaveActive();
      if (wpWebamp) {
        try { wpWebamp.setTracksToPlay([]); } catch(e){}
        wpStopWebamp();
        wpSyncFromWebamp();
      }
    }
  }
  const d = document.getElementById('wpDialog');
  if (d && !d.classList.contains('hidden')) wpOpenPlaylistModal();
}
function wpOpenPlaylistModal(){
  const d = document.getElementById('wpDialog');
  if (!d) return;
  const m = document.getElementById('wpSearchModal');
  if (m) m.classList.add('hidden');
  document.getElementById('wpDialogTitle').textContent = 'Playlists';
  const ids = Object.keys(userPlaylists);
  let html = '';
  if (!ids.length) html += '<div class="wp-dialog-note">Keine Playlists vorhanden.</div>';
  else {
    html += '<div class="wp-dialog-list">';
    ids.forEach(id => {
      const pl = userPlaylists[id] || {};
      const active = id === wpActivePlaylistId;
      html += '<div class="wp-dialog-row' + (active ? ' active' : '') + '">'
        + '<div class="wp-dialog-meta"><span class="wp-dialog-title">' + wpEsc(pl.name || 'Playlist') + '</span>'
        + '<span class="wp-dialog-sub">' + (pl.tracks ? pl.tracks.length : 0) + ' Tracks</span></div>'
        + '<div class="wp-dialog-actions">'
        + (active ? '<span class="wp-dialog-badge">Aktiv</span>'
                 : '<button type="button" class="wp-dialog-btn" data-pl-load="' + wpEsc(id) + '">Laden</button>')
        + '<button type="button" class="wp-dialog-btn danger" data-pl-delete="' + wpEsc(id) + '">Löschen</button>'
        + '</div></div>';
    });
    html += '</div>';
  }
  html += '<div class="wp-dialog-actions"><button type="button" class="wp-dialog-btn primary" data-pl-new="1">Neue Playlist</button></div>';
  document.getElementById('wpDialogBody').innerHTML = html;
  const body = document.getElementById('wpDialogBody');
  body.querySelectorAll('[data-pl-load]').forEach(b => b.addEventListener('click', () => {
    wpApplyActivePlaylist(b.dataset.plLoad);
    wpOpenPlaylistModal();
  }));
  body.querySelectorAll('[data-pl-delete]').forEach(b => b.addEventListener('click', () => {
    if (window.confirm('Playlist löschen?')) {
      wpDeletePlaylist(b.dataset.plDelete);
      wpOpenPlaylistModal();
    }
  }));
  const nb = body.querySelector('[data-pl-new]');
  if (nb) nb.addEventListener('click', wpNewPlaylist);
  d.classList.remove('hidden');
}
function wpClearPlaylist(){
  const pid = wpEnsureActivePlaylist();
  if (!pid || !userPlaylists[pid]) return;
  userPlaylists[pid].tracks = [];
  savePlaylists();
  if (wpWebamp) {
    try { wpWebamp.setTracksToPlay([]); } catch(e){}
    wpStopWebamp();
    wpSyncFromWebamp();
  }
}
function wpOpenClearModal(){
  const d = document.getElementById('wpDialog');
  if (!d) return;
  const m = document.getElementById('wpSearchModal');
  if (m) m.classList.add('hidden');
  const pid = wpEnsureActivePlaylist();
  const pl = userPlaylists[pid] || { name: 'Playlist', tracks: [] };
  document.getElementById('wpDialogTitle').textContent = 'Playlist leeren';
  document.getElementById('wpDialogBody').innerHTML =
    '<div class="wp-dialog-note"><strong>' + wpEsc(pl.name || 'Playlist') + '</strong><br>'
    + (pl.tracks ? pl.tracks.length : 0) + ' Tracks werden entfernt.</div>'
    + '<div class="wp-dialog-actions">'
    + '<button type="button" class="wp-dialog-btn danger" data-clear-confirm="1">Alle löschen</button>'
    + '<button type="button" class="wp-dialog-btn" data-clear-cancel="1">Abbrechen</button>'
    + '</div>';
  const body = document.getElementById('wpDialogBody');
  const conf = body.querySelector('[data-clear-confirm]');
  if (conf) conf.addEventListener('click', () => { wpClearPlaylist(); wpCloseDialog(); });
  const canc = body.querySelector('[data-clear-cancel]');
  if (canc) canc.addEventListener('click', wpCloseDialog);
  d.classList.remove('hidden');
}
function wpRemoveTrack(index){
  const pid = wpEnsureActivePlaylist();
  const pl = userPlaylists[pid];
  if (!pl || !pl.tracks || !pl.tracks[index]) return;
  pl.tracks.splice(index, 1);
  savePlaylists();
  if (wpWebamp) {
    try { wpWebamp.setTracksToPlay(wpTracksForPlaylist(pid)); } catch(e){}
    wpStopWebamp();
    wpSyncFromWebamp();
  }
}
function wpOpenRemoveModal(){
  const d = document.getElementById('wpDialog');
  if (!d) return;
  const m = document.getElementById('wpSearchModal');
  if (m) m.classList.add('hidden');
  const pid = wpEnsureActivePlaylist();
  const pl = userPlaylists[pid] || { name: 'Playlist', tracks: [] };
  const tracks = pl.tracks || [];
  document.getElementById('wpDialogTitle').textContent = 'Tracks entfernen';
  let html = '<div class="wp-dialog-note"><strong>' + wpEsc(pl.name || 'Playlist') + '</strong> \u2014 Track aus der aktuellen Playlist entfernen</div>';
  if (!tracks.length) {
    html += '<div class="wp-empty">Playlist ist leer.</div>';
  } else {
    html += '<div class="wp-dialog-list">';
    tracks.forEach((t, i) => {
      html += '<div class="wp-dialog-row">'
        + '<div class="wp-dialog-meta"><span class="wp-dialog-title">' + wpEsc(t.title || t.key || '') + '</span>'
        + '<span class="wp-dialog-sub">' + wpEsc(t.artist || '') + '</span></div>'
        + '<button type="button" class="wp-dialog-btn danger" data-remove-index="' + i + '">Entfernen</button>'
        + '</div>';
    });
    html += '</div>';
  }
  html += '<div class="wp-dialog-actions"><button type="button" class="wp-dialog-btn" data-remove-close="1">Schließen</button></div>';
  document.getElementById('wpDialogBody').innerHTML = html;
  const body = document.getElementById('wpDialogBody');
  body.querySelectorAll('[data-remove-index]').forEach(b => b.addEventListener('click', () => {
    wpRemoveTrack(parseInt(b.dataset.removeIndex, 10));
    wpOpenRemoveModal();
  }));
  const close = body.querySelector('[data-remove-close]');
  if (close) close.addEventListener('click', wpCloseDialog);
  d.classList.remove('hidden');
}
function wpStopWebamp(){
  if (!wpWebamp) return;
  try { wpWebamp.store.dispatch({ type: 'STOP' }); } catch(e){}
  try { if (typeof wpWebamp.pause === 'function') setTimeout(() => wpWebamp.pause(), 50); } catch(e){}
  try { if (typeof wpWebamp.pause === 'function') setTimeout(() => wpWebamp.pause(), 250); } catch(e){}
}
async function wpEnterMp3(){
  if (currentMode === 'mp3') return;
  window.scrollTo(0, 0);
  currentMode = 'mp3';
  wpLastRadioChannel = currentChannel || (channels[0] && channels[0].id) || null;
  try { a1.pause(); a2.pause(); } catch(e){}
  isPlaying = false;
  stopExtras();
  wpUpdateModeUI();
  updateDocumentTitle();
  try {
    await wpEnsureInit();
    if (wpWebamp) {
      wpSyncFromWebamp();
      wpStopWebamp();
    }
  } catch(err){
    console.error(err);
    alert('Webamp could not be loaded: ' + err.message);
  }
  wpUpdateModeUI();
  setTimeout(wpScaleWebamp, 80);
}
function wpEnterRadio(){
  if (currentMode !== 'mp3') return;
  if (wpWebamp) {
    try {
      const st = wpWebamp.store && wpWebamp.store.getState();
      if (st && st.media && st.media.status === 'PLAYING') wpWebamp.pause();
    } catch(e){}
    document.querySelectorAll('#webamp audio, #webampHost audio').forEach(a => { try { a.pause(); } catch(e){} });
  }
  currentMode = 'radio';
  wpUpdateModeUI();
  updateDocumentTitle();
  const target = wpLastRadioChannel || (channels[0] && channels[0].id) || null;
  if (target) {
    if (channels.some(c => c.id === target)) selectChannel(target);
    else if (channels.length) selectChannel(channels[0].id);
  }
}
// ===================== Webamp mode UI (wheel) =====================
let wpPrevMode = false;
function wpUpdateModeUI(){
  const mp3 = currentMode === 'mp3';
  const rBtn = document.getElementById('modeRadioBtn');
  if (rBtn) rBtn.classList.toggle('active', !mp3);
  const mBtn = document.getElementById('modeMp3Btn');
  if (mBtn) mBtn.classList.toggle('active', mp3);
  if (document.body) document.body.classList.toggle('mp3-mode', mp3);
  const view = document.getElementById('mp3View');
  if (view) view.classList.toggle('hidden', !mp3);
  const modal = document.getElementById('wpSearchModal');
  if (modal && !mp3) modal.classList.add('hidden');
  if (mp3 && !wpPrevMode) {
    const w = document.getElementById('wheelView');
    const l = document.getElementById('listView');
    if (w) w.classList.add('hidden');
    if (l) l.classList.add('hidden');
  }
  if (!mp3 && wpPrevMode) {
    const w = document.getElementById('wheelView');
    const l = document.getElementById('listView');
    if (w) w.classList.remove('hidden');
    if (l) l.classList.remove('hidden');
    applyView();
  }
  const hosts = [document.getElementById('webampHost'), document.getElementById('webamp')];
  document.querySelectorAll('.webamp-desktop').forEach(el => hosts.push(el));
  hosts.forEach(el => { if (el) el.style.display = mp3 ? 'block' : 'none'; });
  if (mp3) { wpScaleWebamp(); requestAnimationFrame(wpScaleWebamp); }
  wpPrevMode = mp3;
}

const radioBtn = document.getElementById('modeRadioBtn');
if (radioBtn) radioBtn.addEventListener('click', wpEnterRadio);
const mp3Btn = document.getElementById('modeMp3Btn');
if (mp3Btn) mp3Btn.addEventListener('click', wpEnterMp3);
wpInitUI();
wpUpdateModeUI();