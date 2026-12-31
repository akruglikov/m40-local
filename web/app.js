'use strict'
const $=id=>document.getElementById(id)
const statuses={1:'Идёт уборка',2:'В ожидании',3:'Пауза',4:'Ошибка',5:'Возвращается на базу',6:'Заряжается',7:'Моет пол',8:'Сушка',9:'Промывка',10:'Едет на промывку',11:'Строит карту',12:'Комбинированная уборка',13:'Заряжен',14:'Обновление',19:'Проверка воды',21:'Промывка на паузе',22:'Очистка контейнера',23:'Ручное управление',30:'Очистка станции'}
const tasks={0:'Нет активной задачи',1:'Вся квартира',2:'Уборка зоны',3:'Уборка комнат',4:'Точечная уборка',5:'Построение карты',6:'Вся квартира на паузе',7:'Зона на паузе',8:'Комнаты на паузе',31:'Вся квартира',32:'Уборка зоны',33:'Уборка комнат'}
const base=['Ожидание','Промывка','Сушка','Возврат','Пауза','Подготовка','Подача воды','К сушке']
const options={mode:['Сухая','Влажная','Сухая и влажная','Сначала сухая'],power:['Тихая','Обычная','Высокая','Турбо'],water:['Низкая','Средняя','Высокая']}
const text=(id,t)=>$(id).textContent=tr(t)
const show=(id,on)=>$(id).hidden=!on
const key=location.hash.slice(1)||sessionStorage.getItem('m40')
const mobileRole=new URLSearchParams(location.search).get('role')
if(mobileRole==='direct'||mobileRole==='server'){
 show('modeMenu',true)
 text('modeMenu',(mobileRole==='direct'?'Телефон':'Домашний сервер')+' · Сменить режим')
 $('modeMenu').onclick=()=>location.replace('/phone.html?choose#'+key)
 if(mobileRole==='direct')$('timed').parentElement.hidden=true
 else show('reconnect',false)
}
if(location.hash){history.replaceState(null,'',location.pathname+location.search);sessionStorage.setItem('m40',key)}
let profile={},busy=false,timer,setup=false,chosen=null,dirty=false,points=[],loaded=null
function note(t='',ok=false){text('notice',t);$('notice').className=ok?'ok':'';show('notice',!!t)}
async function api(path,data={}){
 const r=await fetch('/api/'+path,{method:'POST',headers:{'Content-Type':'application/json',Authorization:'Bearer '+key},body:JSON.stringify(data),signal:AbortSignal.timeout(33000)})
 if(r.status===401){sessionStorage.removeItem('m40');show('login',true);show('dashboard',false);show('setup',false);text('link','Нет доступа');throw Error('Откройте ссылку из окна сервера.')}
 if(path==='assembly'||path==='plan'||path==='survey'||path==='frame'){
  if(!r.ok)throw Error(tr('Снимок недоступен. Обновите список.'))
  return r.blob()
 }
 const value=await r.json()
 if(!r.ok)throw Error(value.Error||'Проверьте параметры запроса.')
 return value
}
function connectForm(on){
 setup=on;show('setup',on);show('dashboard',!on)
 if(!on)return
 chosen=null;clearTimeout(timer)
 $('ip').value=profile.IP||'';$('token').value=''
 $('token').required=!profile.Paired
 $('token').placeholder=profile.Paired?'Оставить сохранённый токен':'32 символа'
 text('setupTitle',profile.Paired?'Адрес M40':'Подключение M40')
 text('results','');show('cancel',profile.Paired)
}
function choice(parent,name,fn){
 const b=document.createElement('button');b.type='button';b.textContent=['quick','saved'].includes(parent)?name:tr(name);b.className='light';b.onclick=fn;$(parent).append(b)
}
function rectangle(coords=points){
 if(coords.length!==4)return null
 const [a,b,c,d]=coords
 return [Math.min(a,c),Math.min(b,d),Math.max(a,c),Math.max(b,d)]
}
function draw(){
 const ink=$('ink');ink.replaceChildren()
 const r=rectangle()
 overlays(ink)
 if(r&&boxTool()){
 const box=document.createElementNS(ink.namespaceURI,'rect')
 for(const [k,v] of Object.entries({x:r[0],y:r[1],width:r[2]-r[0],height:r[3]-r[1]}))box.setAttribute(k,v)
 ink.append(box)
 }
 for(let i=0;i<points.length;i+=2){
 const dot=document.createElementNS(ink.namespaceURI,'circle')
 dot.setAttribute('cx',points[i]);dot.setAttribute('cy',points[i+1]);dot.setAttribute('r',Math.max(2,(profile.Plan?.Width||0)/90));ink.append(dot)
 }
 $('commit').disabled=busy||tool()==='mirror'&&!mirrorApproved()||(!localTools.includes(tool())&&!idle()&&(tool()!=='rooms'||!!preview))
 $('clean').disabled=!r||!idle()||!profile.Ready||busy
}
$('ink').onclick=e=>{
 if(!(profile.Ready||profile.Plan?.Pending&&profile.Plan.Editable)||busy)return
 const rect=e.currentTarget.getBoundingClientRect(),p=profile.Plan
 if(!pointLimit())return
 if(points.length>=pointLimit())points=[]
 points.push(Math.round((e.clientX-rect.left)*p.Width/rect.width),Math.round((e.clientY-rect.top)*p.Height/rect.height))
 if(tool()==='mirror')previewPlanMirror()
 draw()
}
$('clear').onclick=()=>{points=[];resetPreview();draw()}
async function renderPlan(){
 const p=profile.Plan
 const edit=p&&(profile.Ready||p.Pending&&p.Editable)
 show('mirrorPlan',edit);show('tools',edit);show('source',p);show('board',p);show('zones',edit)
 text('source',p?.Pending?'Локальная копия':profile.Ready?'Сверено':'Снимок')
 show('verify',p?.Usable&&!profile.Ready)
 if(!p){text('guide','Запросите снимок карты или постройте новый план.');return}
 text('guide',p.Pending&&p.Editable?'Доступны правки локальной копии. Для уборки по комнатам и зонам получите свежий план, откройте его в архиве и сверьте.':!p.Usable?'Снимок без координат. Получите новый план.':'Сверьте этаж, комнаты и базу.')
 if(loaded!==p.Hash){
 points=[];setupEditor(p)
 const img=URL.createObjectURL(await api('plan'))
 if(loaded!==null)URL.revokeObjectURL($('map').src)
 $('map').src=img;loaded=p.Hash
 $('ink').setAttribute('viewBox',[0,0,p.Width,p.Height].join(' '))
 $('saved').replaceChildren()
 for(const z of p.Zones||[])choice('saved',z.Label,()=>{points=z.Rect.slice();$('repeat').value=z.Repeat;draw()})
 }
 draw()
}
function idle(){
 const s=profile.State,v=s?.Values
 return !!v&&[2,6,8,13].includes(v.status)&&!v.task&&!s.Issues.length
}
function buttons(){
 const v=profile.State?.Values||{}
 const locked=busy||!profile.State||v.status===11||v.status===14||v.task===5
 for(const b of document.querySelectorAll('[data-act]')){
 const name=b.dataset.act
 b.hidden=(name==='wash'&&!profile.State?.CanWash)||(name==='resume'&&(v.status!==3||v.washing===4))||(name==='start'&&(v.status===3||profile.State?.CanWash))
 b.disabled=locked||(name==='start'&&!idle())||(name==='resume'&&profile.State?.Issues.length>0)
 }
 $('apply').disabled=busy||!idle()||!dirty
 $('verify').disabled=busy||!profile.State
 for(const id of ['refresh','reconnect','discover','cancel'])$(id).disabled=busy
 $('pair').querySelector('button:not([type])').disabled=busy
 for(const id of Object.keys(options))$(id).disabled=busy||!idle()||v[id]===undefined
 updatePickStart()
 draw()
}
function restore(){
 for(const id of Object.keys(options))$(id).value=profile.State?.Values[id]??''
 dirty=false;buttons()
}
for(const [id,names] of Object.entries(options)){
 names.forEach((s,i)=>$(id).add(new Option(tr(s),i+(id==='power'?0:1))))
 $(id).onchange=()=>{dirty=true;buttons()}
}
$('reset').onclick=restore
async function render(p){
 profile=p
 text('link',!p.Paired?'Настройка':p.Error?'Нет связи':'В сети')
 if(!p.Paired&&mobileRole==='server'){show('dashboard',false);note('Подключите M40 на домашнем сервере.');return}
 connectForm(!p.Paired)
 if(!p.Paired)return
 const s=p.State,v=s?.Values||{}
 text('device',p.IP+' · ID '+p.ID)
 text('status',s?(statuses[v.status]||'Состояние '+v.status):'Робот недоступен')
 text('battery',v.battery===undefined?'':v.battery+' %')
 text('minutes',v.minutes===undefined?'—':new Intl.NumberFormat(document.documentElement.lang,{style:'unit',unit:'minute',unitDisplay:'short'}).format(v.minutes))
 text('area',v.area===undefined?'—':v.area+' m²')
 text('wash',base[v.washing]||'—')
 text('sub',p.Error||[tasks[v.task],options.mode[v.mode-1],options.power[v.power]].filter(Boolean).map(tr).join(' · '))
 show('issues',s?.Issues.length);text('issues',s?.Issues.join('\n')||'')
 text('stamp',new Date().toLocaleTimeString(document.documentElement.lang))
 if(!dirty)restore()
 await renderPlan()
 await panel(p)
}
async function run(fn,auto=false){
 if(busy)return
 clearTimeout(timer);busy=true;buttons()
 if(!auto)note()
 try{await fn()}
 catch(err){
 if(err instanceof TypeError||err.name==='TimeoutError'){
 profile.State=null;text('link','Нет связи')
 note('Сервер не ответил. Проверьте состояние перед повтором.')
 }else note(err.message)
 }finally{
 busy=false;buttons()
 if(!setup&&$('login').hidden)timer=setTimeout(()=>refresh(true),profile.Stream?.Active||profile.Series?.Running?3000:profile.State?.Values.task?6000:15000)
 }
}
function refresh(auto=false){return run(async()=>render(await api('state')),auto)}
$('refresh').onclick=()=>refresh()
$('reconnect').onclick=()=>{note();connectForm(true)}
$('cancel').onclick=()=>{connectForm(false);refresh()}
$('ip').oninput=()=>{chosen=null}
$('discover').onclick=()=>run(async()=>{
 text('results','Поиск miIO…')
 const list=await api('discover')
 text('results',list.length?'Модель проверим при подключении.':'Нет ответов. Укажите адрес вручную.')
 for(const f of list)choice('results',(f.ID===profile.ID?'Ваш M40':'miIO')+' · '+f.IP+' · '+f.ID,()=>{
 chosen=f;$('ip').value=f.IP;text('results','Выбрано устройство '+f.ID);$('token').focus()
 })
})
$('pair').onsubmit=e=>{
 e.preventDefault()
 run(async()=>{
 const token=$('token').value;$('token').value=''
 await render(await api('pair',{IP:$('ip').value.trim(),ID:chosen?.ID||0,Token:token}))
 note('Подключение сохранено.',true)
 })
}
$('verify').onclick=()=>{
 if(confirm(tr('Этаж, комнаты и база совпадают с действующей картой этого M40? Иначе уборка может начаться в другом месте.')))run(async()=>render(await api('verify-plan',{Hash:profile.Plan.Hash})))
}
function send(path,body){
 run(async()=>{
 await api(path,body)
 dirty=false;note(path==='action'?'M40 принял команду.':'Настройки сохранены.',true)
 await new Promise(resolve=>setTimeout(resolve,3100))
 await render(await api('state'))
 })
}
$('settings').onsubmit=e=>{
 e.preventDefault()
 const Settings={}
 for(const id of Object.keys(options))if($(id).value!=='')Settings[id]=Number($(id).value)
 send('settings',{Settings})
}
for(const b of document.querySelectorAll('[data-act]'))b.onclick=()=>{
 const Action=b.dataset.act
 if(Action==='pause'||confirm(b.textContent+'?'))send('action',{Action,Task:profile.State.Values.task||0})
}
$('clean').onclick=()=>{
 if(rectangle()&&confirm(tr('Начать уборку выделенной зоны?')))send('action',{Action:'areas',Rect:rectangle(),Repeat:Number($('repeat').value),Hash:profile.Plan.Hash})
}
window.addEventListener('DOMContentLoaded',()=>{if(key)refresh();else{show('login',true);text('link','Нужна ссылка')}})
