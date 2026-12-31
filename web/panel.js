'use strict'
const tool=()=>$('tool').value
const localTools=['zone','draft','boundary','outline','keep','mirror','name']
const roomTools=['rooms','merge','split','name','sendName','boundary']
const polygons=['boundary','outline','keep']
const names={line:'Стена',mop:'Без влажной уборки',rect:'Запретная зона',addcpt:'Ковёр',nocpt:'Исключение ковра',patch:'Граница',mirror:'Зеркало',zone:'Частая зона',draft:'Черновик ковра'}
const commandNames={survey:'Пересоздать карту',pauseMap:'Пауза построения',resumeMap:'Продолжить построение',finishMap:'Завершить построение',start:'Уборка квартиры',areas:'Уборка зоны',rooms:'Уборка комнат',dock:'На базу',pause:'Пауза',resume:'Продолжение',wash:'Продолжение промывки'}
let preview=null,jobMap=''
const roomIDs=()=>checked('rooms')
function pointLimit(){
 if(polygons.includes(tool()))return 128
 if(['name','sendName','rooms','merge'].includes(tool()))return 0
 return tool()==='mirror'?6:4
}
function boxTool(){return !['line','split','mirror'].includes(tool())}
function resetPreview(){planRequest++;planMirrorKey='';show('planMask',false);preview=null;text('preview','');updateTool()}
function check(parent,label,id){
 const l=document.createElement('label'),b=document.createElement('input')
 b.type='checkbox';b.value=id
 l.className='check';l.append(b,label);$(parent).append(l)
}
function checked(id){return Array.from($(id).querySelectorAll(':checked'),n=>Number(n.value))}
function updateTool(){
 const t=tool(),local=localTools.includes(t)
 show('rooms',roomTools.includes(t))
 show('saved',t==='clean')
 show('labelBox',['zone','name'].includes(t))
 show('passes',['clean','zone'].includes(t))
 show('commit',t!=='clean');show('clean',t==='clean')
 text('commit',local?'Сохранить':t==='rooms'?(preview?'Начать уборку':'Показать зоны'):'Отправить на M40')
 const tips={mirror:'Укажите два края зеркала и коснитесь отражения за линией.',rooms:'Выберите одну или несколько комнат. Перед запуском появится расчёт покрытия.',name:'Выберите одну комнату. Пустое имя вернёт номер.',sendName:'Выберите переименованную комнату. Будут переданы все сохранённые названия.',merge:'Выберите две соседние комнаты.',split:'Выберите комнату и проведите линию через неё двумя касаниями.',line:'Укажите два конца стены.',addcpt:'Укажите два угла ковра. Отправка требует включённого подъёма салфеток.',draft:'Отметьте два угла. Черновик можно отправить позже из списка элементов.'}
 let tip=tips[t]||'Коснитесь двух противоположных углов зоны.'
 if(polygons.includes(t))tip=(t==='boundary'?'Сначала выберите комнату. ':'')+'Две точки задают прямоугольник, три и более — контур. Это локальная правка, она не ставит стену для робота.'
 text('tip',tip)
}
$('tool').onchange=()=>{points=[];resetPreview();draw()}
$('rooms').onchange=()=>{resetPreview();draw()}
$('track').onchange=draw
function overlays(ink){
 const p=profile.Plan
 if(!p)return
 function shape(tag,attrs,cls){
  const el=document.createElementNS(ink.namespaceURI,tag)
  for(const [k,v] of Object.entries(attrs))el.setAttribute(k,v)
  el.setAttribute('class',cls);ink.append(el);return el
 }
 function box(r,cls){shape('rect',{x:Math.min(r[0],r[2]),y:Math.min(r[1],r[3]),width:Math.abs(r[2]-r[0]),height:Math.abs(r[3]-r[1])},cls)}
 for(const s of p.Shapes||[]){
  const r=s.Points
  if(!r?.length||['patch','zone'].includes(s.Kind))continue
  if(['line','mirror'].includes(s.Kind))shape('polyline',{points:r.slice(0,4).join(' ')},s.Kind)
  else box(r,s.Kind)
 }
 if($('track').checked){
  let d='',linked=false
  for(const q of profile.Stream?.Track||[]){
   if(q.Map!==p.MapID||q.Step!==p.Step){linked=false;continue}
   const x=(q.X-p.Left)/p.Step,y=(p.Top-q.Y)/p.Step
   if(x<0||x>p.Width||y<0||y>p.Height){linked=false;continue}
   d+=(!linked||q.Gap?'M':'L')+x+' '+y+' ';linked=true
  }
  if(d)shape('path',{d},'track')
 }
 for(const r of preview?.Rects||[])box(r,'preview')
 if(roomTools.includes(tool())){
  const selected=roomIDs()
  for(const [id,[x,y]] of Object.entries(p.Centers||{})){
   const label=shape('text',{x,y,'text-anchor':'middle','font-size':p.Width/26},selected.includes(Number(id))?'chosen':'room')
   label.textContent=p.Rooms[id].slice(0,14)
   if(!pointLimit())label.onclick=e=>{
    e.stopPropagation()
    $('rooms').querySelector('input[value="'+id+'"]').click()
   }
  }
 }
 if(points.length>=4&&(!boxTool()||points.length>4))shape(polygons.includes(tool())?'polygon':'polyline',{points:(tool()==='mirror'?points.slice(0,4):points).join(' ')},'selection')
}
function setupEditor(p){
 text('shapes','');text('rooms','')
 for(const [id,label] of Object.entries(p.Rooms||{}))check('rooms',label,id)
 for(const s of p.Shapes||[]){
  const local=['zone','mirror','patch','draft'].includes(s.Kind)
  if(p.Pending&&!local)continue
  const title=(names[s.Kind]||s.Kind)+' · '+(s.Label||s.Index+1)
  if(s.Kind==='nocpt')continue
  if(s.Points?.length)choice('shapes','Показать · '+title,()=>{
   if(p.Pending){$('tool').value=({patch:'outline',draft:'draft',zone:'zone',mirror:'mirror'})[s.Kind]}else $('tool').value=({patch:'outline',draft:'addcpt',zone:'clean',mirror:'mirror'})[s.Kind]||s.Kind
   points=s.Points.slice();resetPreview();draw();$('board').scrollIntoView({block:'center'})
  })
  choice('shapes',(local?'Удалить · ':'Удалить на M40 · ')+title,()=>{
   if(confirm('Удалить '+title+(local?' на сервере?':' на M40? Список зон будет перезаписан по снимку.')))change(local?'edit':'sync',{Hash:p.Hash,Action:local?'remove':s.Kind,Kind:s.Kind,Index:s.Index})
  })
 }
 if(!p.Shapes?.length)text('shapes','Пока нет элементов.')
 for(const opt of $('tool').options)opt.disabled=opt.hidden=!!p.Pending&&!localTools.includes(opt.value)
 $('tool').value=p.Pending?'outline':'clean';resetPreview()
}
function change(path,body){
 run(async()=>{
  try{await api(path,body)}catch(err){if(path==='sync')await render(await api('state'));throw err}
  if(path==='edit'||path==='sync'){$('label').value='';points=[];loaded=profile.Plan?.Hash}
  if(['sync','scene','mapping'].includes(path))await new Promise(r=>setTimeout(r,3100))
  await render(await api('state'))
  if(path==='sync'&&profile.Plan?.Pending){note('Требуется синхронизация');return}
  if(path==='stream')return
  note(({edit:'Правка сохранена на сервере.',sync:'M40 принял изменения.',schedule:'Сценарии сохранены.',select:'План открыт для сверки.',scene:'M40 принял команду.',mapping:'M40 принял команду.'})[path]||'Запрос принят.',true)
 })
}
$('commit').onclick=()=>{
 const Action=tool(),Rooms=roomIDs()
 const payload={Action,Rooms,Room:Rooms[0]||0,Points:points,Rect:rectangle()||[0,0,0,0],Repeat:Number($('repeat').value),Hash:profile.Plan.Hash,Label:$('label').value.trim()}
 if(roomTools.includes(Action)&&(Action==='rooms'?!Rooms.length:Rooms.length!==(Action==='merge'?2:1)))return note('Проверьте количество выбранных комнат.')
 if(Action==='rooms'){
  if(!preview)return run(async()=>{
   preview=await api('preview',payload)
   text('preview',preview.Native?'Границы совпадают. Уборка по номерам комнат M40.':'Зон — '+preview.Rects.length+' · покрытие пола '+Math.floor(100*preview.Covered/preview.Total)+' %')
   updateTool();draw()
  })
  payload.Partial=preview.Covered<preview.Total
  if(confirm((payload.Partial?'Часть пола останется вне зон. ':'')+'Начать уборку выбранных комнат?'))send('action',payload)
  return
 }
 if(Action==='mirror'){
  if(!mirrorApproved())return
  payload.Action='reflection'
 }
 if(localTools.includes(Action))return change('edit',payload)
 if(confirm('Изменить карту на самом M40? Убедитесь, что снимок актуален. Соответствующий список будет заменён. После разделения или объединения понадобится свежий снимок.'))change('sync',payload)
}

const weekday=new Intl.DateTimeFormat(document.documentElement.lang,{weekday:'short'})
const week=Array.from({length:7},(_,d)=>weekday.format(new Date(2024,0,d+1)))
week.forEach((day,i)=>check('days',day,i))
$('timed').onchange=()=>show('when',$('timed').checked)
function targets(){
 text('targets','')
 const p=profile.Plan,t=$('jobKind').value
 if(t==='all')return
 if(!profile.Ready)return text('targets','Сначала сверьте план.')
 if(t==='rooms')for(const [id,name] of Object.entries(p.Rooms||{}))check('targets',name,id)
 if(t==='zones')(p.Zones||[]).forEach((z,i)=>check('targets',z.Label,i))
 if(!$('targets').children.length)text('targets','Нет доступных целей.')
}
$('jobKind').onchange=targets
$('addJob').onclick=()=>{
 const timed=$('timed').checked,Kind=$('jobKind').value
 const Job={Label:$('jobName').value.trim(),Kind,Enabled:timed,Time:timed?$('jobTime').value:'',Days:checked('days'),Hash:profile.Plan?.Hash||''}
 if(Kind==='rooms')Job.Rooms=checked('targets')
 if(Kind==='zones')Job.Zones=checked('targets')
 if(!timed||confirm('Разрешить автоматическую уборку в выбранные дни по часам сервера?'))change('schedule',{Action:'add',Job,Revision:profile.Log.Revision})
}
function line(parent,label){
 const p=document.createElement('p');p.textContent=label;$(parent).append(p)
}
function routines(p){
 const rev=p.Log.Revision
 text('jobs','');text('clock',p.Storage||tr('Сервер')+' · '+p.Clock)
 if(jobMap!==p.Plan?.Hash+String(p.Ready)){jobMap=p.Plan?.Hash+String(p.Ready);targets()}
 for(const [Index,j] of (p.Log.Jobs||[]).entries()){
  const mismatch=j.Kind!=='all'&&(!p.Ready||p.Plan?.Hash!==j.Hash)
  line('jobs',j.Label+' · '+(j.Time?j.Time+' '+j.Days.map(d=>week[d]).join(', ')+(j.Enabled?'':' · выключено'):'вручную')+(mismatch?' · план изменился, пересоздайте сценарий':''))
  const req={Index,Revision:rev}
  if(!mismatch)choice('jobs','Запустить сейчас',()=>{if(confirm(tr('Запустить')+' «'+j.Label+'»?'))change('scene',{...req,Action:j.Label})})
  if(j.Time)choice('jobs',j.Enabled?'Выключить':'Включить расписание',()=>{
   if(j.Enabled||confirm('Включить автоматическую уборку?'))change('schedule',{...req,Action:'toggle'})
  })
  choice('jobs','Удалить',()=>{if(confirm(tr('Удалить')+' «'+j.Label+'»?'))change('schedule',{...req,Action:'delete'})})
 }
 text('journal',p.Log.History?.length?'':'Здесь появятся команды и ошибки.')
 for(const e of p.Log.History||[])line('journal',e.When+' · '+(tr(commandNames[e.Message])||e.Message))
}
$('metrics').onclick=()=>run(async()=>{
 const m=await api('metrics')
 text('totals','')
 line('totals',(m.count??'—')+' уборок · '+(m.area??'—')+' м² · '+(m.minutes??'—')+' мин')
 for(const [k,label] of Object.entries({brush:'Основная щётка',side:'Боковая щётка',filter:'Фильтр',mop:'Салфетки',detergent:'Моющее средство'})){
  if(m[k]!=null||m[k+'Hours']!=null)line('totals',label+' · '+(m[k]??'—')+' % · '+(m[k+'Hours']??'—')+' ч')
 }
})
const pages=['home','floor','jobsPage','summary']
function go(id){
 const page=id==='build'?'floor':id
 for(const name of pages)show(name,name===page)
 for(const b of document.querySelectorAll('[data-page]')){
  if(b.dataset.page===page)b.setAttribute('aria-current','page')
  else b.removeAttribute('aria-current')
 }
 sessionStorage.setItem('m40page',page)
 if(id==='build')$('build').scrollIntoView({block:'start'})
 else window.scrollTo(0,0)
}
for(const b of document.querySelectorAll('[data-go],[data-page]'))b.onclick=()=>go(b.dataset.go||b.dataset.page)
const lastPage=sessionStorage.getItem('m40page')
if(pages.includes(lastPage))go(lastPage)
function home(p){
 const j=p.Log.Jobs||[]
 const next=[]
 const now=p.Clock.slice(0,5)
 text('quick','')
 for(const [Index,job] of j.entries()){
  if(job.Kind!=='all'&&(!p.Ready||job.Hash!==p.Plan?.Hash))continue
  if(job.Enabled&&job.Time){
   const day=p.Weekday
   for(const d of job.Days){
    let offset=(d-day+7)%7
    if(!offset&&job.Time<=now)offset=7
    next.push({time:offset+job.Time,label:tr(week[d])+' · '+job.Time+' · '+job.Label})
   }
  }
  if($('quick').childElementCount<4)choice('quick',job.Label,()=>{if(confirm(tr('Запустить')+' «'+job.Label+'»?'))change('scene',{Index,Revision:p.Log.Revision})})
 }
 renderPicker()
 text('next',next.sort((a,b)=>a.time.localeCompare(b.time))[0]?.label||'Нет активных расписаний')
 text('homeMap',p.Ready?'План подтверждён':p.Plan?.Pending?'Требуется синхронизация':p.Plan?'Сверьте план':'Нет карты')
}
// Keep the home selection separate from unsaved edits on the Map tab.
let pickMode='',pickHash='',pickPoints=[],pickIDs=[],pickZone=-1,pickVersion=0,pickPreview=null
const pickZones=p=>[...(p.Zones||[]),...(p.ReviewZones||[])]
function resetPick(){
 pickVersion++;pickPoints=[];pickIDs=[];pickZone=-1;pickPreview=null
 $('pickRepeat').value='1'
 text('pickResult','')
}
function chooseMode(mode){
 pickMode=mode===pickMode?'':mode
 resetPick()
 renderPicker()
}
$('pickZone').onclick=()=>chooseMode('areas')
$('pickRooms').onclick=()=>chooseMode('rooms')
$('pickClear').onclick=()=>{resetPick();renderPicker()}
$('pickRepeat').onchange=checkPick
function toggleRoom(id){
 pickIDs=pickIDs.includes(id)?pickIDs.filter(n=>n!==id):[...pickIDs,id]
 checkPick()
}
$('pickInk').onclick=e=>{
 if(pickMode!=='areas')return
 const box=e.currentTarget.getBoundingClientRect(),p=profile.Plan
 if(pickPoints.length===4)pickPoints=[]
 pickZone=-1
 pickPoints.push(Math.round((e.clientX-box.left)*p.Width/box.width),Math.round((e.clientY-box.top)*p.Height/box.height))
 checkPick()
}
function pickPayload(){
 const Hash=pickHash,Action=pickMode
 if(Action==='rooms')return pickIDs.length?{Hash,Action,Rooms:pickIDs}:null
 const Rect=rectangle(pickPoints)
 return Rect?{Hash,Action,Rect,Repeat:Number($('pickRepeat').value)}:null
}
async function checkPick(){
 const version=++pickVersion,body=pickPayload()
 pickPreview=null
 text('pickResult',body?'…':'')
 renderPicker()
 if(!body)return
 try{
  const result=await api('quick-preview',body)
  if(version!==pickVersion)return
  pickPreview=result
  text('pickResult',body.Action==='rooms'?(result.Native?pickIDs.map(id=>profile.Plan.Rooms[id]).join(', '):tr('Покрытие')+' · '+Math.floor(100*result.Covered/result.Total)+' %'):'')
 }catch(err){
  if(version!==pickVersion)return
  text('pickResult',err.message)
 }
 renderPicker()
}
function drawPick(p,rooms){
 const svg=$('pickInk')
 svg.replaceChildren()
 svg.setAttribute('viewBox',[0,0,p.Width,p.Height].join(' '))
 function add(tag,props){
  const el=document.createElementNS(svg.namespaceURI,tag)
  for(const [k,v] of Object.entries(props))el.setAttribute(k,v)
  svg.append(el)
  return el
 }
 function mark([x,y,u,v],invalid=false){
  add('rect',{x,y,width:u-x,height:v-y,class:invalid?'invalid':''})
 }
 if(rooms){
  for(const r of pickPreview?.Rects||[])mark(r)
  for(const [id,[x,y]] of Object.entries(p.Centers||{})){
   const label=add('text',{x,y,'text-anchor':'middle','font-size':p.Width/25,class:pickIDs.includes(+id)?'chosen':''})
   label.textContent=p.Rooms[id].slice(0,14)
   label.onclick=()=>toggleRoom(+id)
  }
 }else if(pickPoints.length===4)mark(rectangle(pickPoints),!pickPreview&&$('pickResult').textContent!=='…')
 else if(pickPoints.length)add('circle',{cx:pickPoints[0],cy:pickPoints[1],r:p.Width/75})
}
function updatePickStart(){
 const ready=profile.Ready&&profile.Plan?.Hash===pickHash
 $('pickStart').disabled=busy||!ready||!idle()||!pickPreview
}
function renderPicker(){
 const p=profile.Plan,rooms=pickMode==='rooms'
 if(pickHash!==p?.Hash){resetPick();pickHash=p?.Hash}
 show('picker',!!pickMode)
 $('pickZone').setAttribute('aria-expanded',String(pickMode==='areas'))
 $('pickRooms').setAttribute('aria-expanded',String(rooms))
 if(!pickMode)return
 const hasPlan=!!p?.Editable&&loaded===pickHash
 show('pickBody',hasPlan)
 if(hasPlan){
  if($('pickMap').src!==$('map').src)$('pickMap').src=$('map').src
  show('pickRepeatBox',!rooms)
  text('pickTip',rooms?'Выберите комнаты в списке или нажмите на их названия на плане.':pickPoints.length===2?'Теперь укажите противоположный угол.':'Коснитесь двух противоположных углов зоны.')
  const choices=$('pickChoices')
  const focused=Array.from(choices.children).indexOf(document.activeElement)
  choices.replaceChildren()
  function option(name,on,fn){
   const button=document.createElement('button')
   button.className='light';button.textContent=name;button.setAttribute('aria-pressed',String(on))
   button.onclick=fn;choices.append(button)
  }
  if(rooms){
   for(const [id,label] of Object.entries(p.Rooms||{}))option(label,pickIDs.includes(+id),()=>toggleRoom(+id))
  }else{
   pickZones(p).forEach((z,i)=>option(z.Label+(i>=(p.Zones?.length||0)?' ⚠':''),pickZone===i,()=>{
    pickZone=i;pickPoints=z.Rect.slice();$('pickRepeat').value=z.Repeat;checkPick()
   }))
  }
  if(focused>=0)choices.children[focused]?.focus({preventScroll:true})
  drawPick(p,rooms)
 }
 const verify=p?.Usable&&!profile.Ready
 text('pickReason',!p?'Нет карты':!profile.Ready?(verify?'Сверьте план':'Можно выбрать место. Для запуска нужен свежий план M40.'):!profile.State?'Нет связи':!idle()?'Проверьте состояние M40 перед запуском.':'')
 show('pickResolve',!profile.Ready)
 text('pickResolve',verify?'Сверить план':'К карте')
 $('pickResolve').onclick=()=>{if(verify)$('verify').click();else go('floor')}
 text('pickStart',rooms?'Убрать выбранные комнаты':'Убрать зону')
 updatePickStart()
}
$('pickStart').onclick=()=>{
 const body=pickPayload()
 if(!body||!pickPreview||!profile.Ready||profile.Plan?.Hash!==body.Hash||!idle()||busy)return
 let question=tr('Начать уборку выделенной зоны?')
 if(body.Action==='rooms'){
  body.Partial=pickPreview.Covered<pickPreview.Total
  question=(body.Partial?tr('Часть пола останется вне зон.')+' ':'')+tr('Начать уборку')+' · '+body.Rooms.map(id=>profile.Plan.Rooms[id]).join(', ')+'?'
 }
 if(confirm(question))send('action',body)
}
function whySurvey(p){
 const v=p.State?.Values,s=p.Stream
 if(!v)return 'Нет связи'
 if(s.Active||s.Finishing)return 'Дождитесь завершения записи.'
 if(p.State.Issues.length||v.fault!==0)return 'Проверьте ошибки M40'
 if(v.task!==0)return 'Завершите текущую задачу'
 if(![6,13].includes(v.status))return 'Верните M40 на базу'
 if(!(v.battery>=30))return 'Требуется заряд от 30%'
 if(v.washing!==0)return 'Станция занята'
 return ''
}
$('listen').onclick=()=>change('stream',{Action:profile.Stream.Active?'stop':'start'})
$('requestPlan').onclick=()=>$('shots').scrollIntoView({block:'start'})
$('requestShot').onclick=()=>change('stream',{Action:'snapshot'})
$('closeFrame').onclick=()=>$('viewer').close()
let viewerVersion=0,album=[],shotIndex=0,listKey=''
// Display masks are reversible. The robot never receives a wall or changed map.
function paintGlass(id,w,h,data){
 const canvas=$(id)
 show(id,!!(data.Mask||data.Preview))
 if(canvas.hidden)return
 canvas.width=w;canvas.height=h
 const ctx=canvas.getContext('2d'),img=ctx.createImageData(w,h)
 for(const [value,color] of [[data.Mask,[247,250,249,255]],[data.Preview,[227,49,84,155]]]){
  if(!value)continue
  const mask=atob(value)
  if(mask.length!==w*h)throw Error('Размер снимка изменился.')
  for(let i=0;i<mask.length;i++)if(mask.charCodeAt(i))img.data.set(color,i*4)
 }
 ctx.putImageData(img,0,0)
}
let planMirrorKey='',planRequest=0
function mirrorApproved(){return points.length===6&&planMirrorKey===profile.Plan?.Hash+':'+points}
$('mirrorPlan').onclick=()=>{
 $('tool').value='mirror';$('tool').onchange()
 $('board').scrollIntoView({block:'center'})
}
const glassSteps=['Укажите первый край зеркала.','Укажите второй край зеркала.','Коснитесь отражения за линией.','Красным показана область, которая будет скрыта.']
async function previewPlanMirror(){
 const request=++planRequest,p=profile.Plan
 planMirrorKey=''
 show('planMask',false)
 text('preview',glassSteps[points.length/2])
 if(points.length!==6)return
 try{
  const data=await api('reflection',{Action:'plan',Points:points,Hash:p.Hash})
  if(request!==planRequest||p.Hash!==profile.Plan?.Hash)return
  paintGlass('planMask',p.Width,p.Height,data)
  planMirrorKey=p.Hash+':'+points
  draw()
 }catch(e){if(request===planRequest)text('preview',e.message)}
}
let glassView=null,glassLabel='',glassPoints=[],glassDrawing=false,glassRequest=0
function resetGlass(){
 glassRequest++
 glassView=null;glassLabel='';glassPoints=[];glassDrawing=false
 for(const id of ['glass','shotMask','glassInk'])$(id).setAttribute('hidden','')
}
function renderGlass(){
 if(!glassView)return
 const svg=$('glassInk'),w=$('scan').naturalWidth,h=$('scan').naturalHeight
 svg.setAttribute('viewBox',[0,0,w,h].join(' '))
 svg.classList.toggle('drawing',glassDrawing)
 svg.replaceChildren()
 const el=(tag,attrs)=>{
  const n=document.createElementNS(svg.namespaceURI,tag)
  for(const [a,b] of Object.entries(attrs))n.setAttribute(a,b)
  svg.append(n)
 }
 for(const [x1,y1,x2,y2] of [...(glassView.Lines||[]),glassPoints]){
  if(x2!=null)el('line',{x1,y1,x2,y2})
 }
 for(let i=0;i<glassPoints.length;i+=2)el('circle',{cx:glassPoints[i],cy:glassPoints[i+1],r:w/125})
 paintGlass('shotMask',w,h,glassView)
 $('glassInk').removeAttribute('hidden');show('glass',true);show('glassDraw',true)
 text('glassDraw',glassDrawing?'Отмена':'Линия зеркала')
 show('glassSave',glassDrawing)
 $('glassSave').disabled=!glassView.Preview||glassPoints.length!==6
 text('glassTip',glassDrawing?glassSteps[glassPoints.length/2]:glassView.Shared?'Линии действуют на снимках и маршруте этой карты.':'Без привязки к карте. Линия сохранится только на этом снимке.')
 $('glassList').replaceChildren()
 if(!glassDrawing)(glassView.Lines||[]).forEach((_,i)=>choice('glassList',tr('Удалить линию')+' '+(i+1),()=>glassAction('remove',i)))
}
async function glassAction(Action,Index){
 const request=++glassRequest,Label=glassLabel
 $('glassSave').disabled=true
 try{
  const data=await api('reflection',{Action,Label,Index,Hash:glassView?.Hash,Points:glassPoints})
  if(request!==glassRequest)return
  glassView=data
  if(Action!=='preview'){glassPoints=[];glassDrawing=false}
  renderGlass()
 }catch(e){
  if(request!==glassRequest)return
  show('glass',true);text('glassTip',e.message)
  show('glassDraw',!!glassView)
 }
}
$('glassDraw').onclick=()=>{
 glassRequest++;glassDrawing=!glassDrawing;glassPoints=[]
 glassView.Preview=null;renderGlass()
}
$('glassInk').onclick=e=>{
 if(!glassDrawing)return
 glassRequest++
 if(glassPoints.length===6)glassPoints=[]
 const box=e.currentTarget.getBoundingClientRect()
 glassPoints.push(Math.round((e.clientX-box.left)*$('scan').naturalWidth/box.width),Math.round((e.clientY-box.top)*$('scan').naturalHeight/box.height))
 glassView.Preview=null;renderGlass()
 if(glassPoints.length===6)glassAction('preview')
}
$('glassSave').onclick=()=>{if(glassView?.Preview&&glassPoints.length===6)glassAction('add')}
$('assemble').onclick=()=>run(async()=>{
 if(profile.Assembly?.Passes&&!confirm(tr('Заменить предыдущую сборку снимками из галереи?')))return
 const m=await api('assemble')
 await render(await api('state'))
 $('extend').checked=m.Passes<5
 passLimit(m.Passes)
 if(!m.Added)note('Снимки совпадают по охвату. Чтобы получить новые данные, запустите объезд.')
 $('assemblyOpen').click()
})
$('cancelSeries').onclick=()=>change('cancel-series',{})
$('assemblyOpen').onclick=()=>{
 showViewer('Карта из фрагментов',$('assemblyNote').textContent)
 show('shotNav',false)
 viewerImage('assembly')
}
function passLimit(n){
 const limit=$('extend').checked?5-n:5
 for(const option of $('passLimit').options)option.disabled=Number(option.value)>limit
 if(Number($('passLimit').value)>limit)$('passLimit').value=String(limit)
}
function surveyResult(p){
 const r=p.Series||{},m=p.Assembly||{},n=m.Passes||0
 $('assemble').disabled=!!p.Stream.Active||!!r.Running
 show('assemblyOpen',n>0);show('assemblyNote',n>0)
 if(n){
  text('assemblyOpen',tr('Карта из фрагментов')+' · '+m.Fragments+' · '+m.Updated)
  text('assemblyNote',tr('Объезд')+' · '+n+'. '+(m.Added?'Добавлено ячеек · '+m.Added+'. ':'')+tr('Светлым отмечены предположительные участки. Только просмотр, без границ комнат M40.'))
 }
 show('extendRow',n>0&&n<5)
 if(n===5||!n)$('extend').checked=false
 $('extend').onchange=()=>passLimit(n)
 passLimit(n)
 show('seriesSetup',!p.Stream.Active&&!r.Running)
 show('seriesState',!!r.Attempt)
 text('seriesState',tr('Объезд')+' '+r.Attempt+' / '+r.Limit+' · '+tr(r.Message||''))
 show('cancelSeries',!!r.Running&&r.Attempt<r.Limit)
 const s=p.Stream,active=s.Active&&!s.Single
 const saved=s.Archived&&p.Maps?.includes(s.Archived)
 const title=s.SurveyEmpty?'M40 не прислал кадры нового объезда. Сохранена предыдущая запись.':saved?'Получен план M40. Откройте его для сверки.':active&&s.Survey?'Идёт построение карты':s.Image&&s.Partial?(n?'Последняя запись':'Получен только фрагмент. Полного плана с комнатами нет.'):s.Image?'Есть изображение карты без подтверждённых комнат.':''
 const progress=active&&s.Survey&&!saved?(s.Keyframe?'Получен базовый кадр':'Ждём базовый кадр'):''
 text('surveyState',s.SurveyEmpty?title:title?[tr(title),tr(progress),tr('Кадры')+' · '+s.Frames,tr('Пропуски')+' · '+s.Missing].filter(Boolean).join(' · '):'')
 show('surveyOpen',!s.SurveyEmpty&&(!!saved||!!s.Image))
 text('surveyOpen',saved?'Открыть план':s.Partial?'Посмотреть фрагмент':'Открыть снимок')
 $('surveyOpen').onclick=()=>{
  if(saved){
   if(p.Current===saved)$('board').scrollIntoView({block:'center'})
   else if(confirm(tr('Открыть этот план для сверки?')))change('select',{Label:s.Archived})
  }else{
   showViewer(s.Partial?'Фрагмент карты':'Снимок карты',s.Updated)
   show('shotNav',false)
   viewerImage('survey')
  }
 }
}
$('fullPlan').onclick=()=>{
 showViewer('Сохранённый план',profile.Plan?.Pending?'До изменения карты на M40':$('source').textContent)
 show('shotNav',false)
 viewerImage('plan')
}
function clearViewer(){
 resetGlass()
 viewerVersion++
 if($('scan').src)URL.revokeObjectURL($('scan').src)
 $('scan').removeAttribute('src')
 show('scan',false);$('scanTrack').setAttribute('hidden','')
 $('scanTrack').replaceChildren()
}
$('viewer').onclose=clearViewer
function showViewer(title,caption){
 clearViewer()
 text('viewerTitle',title);text('viewerCaption',caption)
 if(!$('viewer').open)$('viewer').showModal()
}
async function viewerImage(path,body={}){
 const version=viewerVersion
 try{
  const blob=await api(path,body)
  if(version!==viewerVersion)return false
  $('scan').src=URL.createObjectURL(blob)
  await $('scan').decode()
  if(version!==viewerVersion)return false
  show('scan',true)
  if(path==='assembly'||path==='frame'||path==='survey'&&!profile.Stream.Active){
   glassLabel=path==='assembly'?'assembly':path==='survey'?'route':body.Label
   glassAction('view')
  }
  return true
 }catch{
  if(version===viewerVersion)text('viewerCaption','Снимок недоступен. Обновите список.')
  return false
 }
}
function openShot(index){
 const shot=album[index]
 if(!shot)return
 shotIndex=index
 showViewer(shot.Partial?'Фрагмент карты':'Снимок карты',shot.Updated+' · '+(index+1)+' / '+album.length)
 show('shotNav',album.length>1)
 $('newer').disabled=index===0
 $('older').disabled=index===album.length-1
 viewerImage('frame',{Label:shot.ID})
}
$('newer').onclick=()=>openShot(shotIndex-1)
$('older').onclick=()=>openShot(shotIndex+1)
$('enlarge').onclick=async()=>{
 const s=profile.Stream
 if(!s.Track?.length)return
 showViewer('Маршрут уборки',[s.Updated,$('pointCount').textContent,!s.Image?tr('Показаны только точки пути.'):null].filter(Boolean).join(' · '))
 show('shotNav',false)
 const svg=$('scanTrack')
 if(s.Image&&s.Step){
  if(!await viewerImage('survey'))return
  svg.setAttribute('viewBox',[0,0,$('scan').naturalWidth,$('scan').naturalHeight].join(' '))
 }else{
  const xs=s.Track.map(q=>q.X),ys=s.Track.map(q=>-q.Y)
  const x=Math.min(...xs),y=Math.min(...ys),w=Math.max(...xs)-x,h=Math.max(...ys)-y
  const span=Math.max(w,h,300)*1.15
  svg.setAttribute('viewBox',[x+(w-span)/2,y+(h-span)/2,span,span].join(' '))
 }
 let d='',prev=null
 for(const q of s.Track){
  const x=s.Image?(q.X-s.Left)/s.Step:q.X,y=s.Image?(s.Top-q.Y)/s.Step:-q.Y
  const gap=q.Gap||prev?.Map!==q.Map||prev?.Step!==q.Step
  d+=(gap?'M':'L')+x+' '+y+' l0 0 '
  prev=q
 }
 const path=document.createElementNS(svg.namespaceURI,'path')
 path.setAttribute('d',d);path.setAttribute('vector-effect','non-scaling-stroke')
 svg.replaceChildren(path);svg.removeAttribute('hidden')
}
function recordings(p){
 const s=p.Stream, shots=p.Shots||[],recording=s.Active&&!s.Single
 const count=s.Track?.length||0
 const ok=s.Track?.some(q=>q.Map===p.Plan?.MapID&&q.Step===p.Plan?.Step)
 show('routeToggle',ok)
 text('shotCount',String(shots.length))
 text('shotResult',s.Single?'Запрашиваем снимок…':recording?'Снимки сохраняются во время записи.':s.Requested?s.Message:'')
 show('noShots',!shots.length&&!s.Active&&!s.Requested)
 show('shotLimit',shots.length>0)
 $('requestShot').disabled=s.Active||!p.State
 const ids=shots.map(f=>f.ID).join(',')
 if(ids!==listKey){
  listKey=ids
  $('shotList').replaceChildren()
  shots.forEach((f,i)=>choice('shotList',f.Updated+' · '+tr(f.Partial?'Фрагмент карты':'Снимок карты'),()=>{
   album=shots;openShot(i)
  }))
 }
 text('feed',s.Single||s.Requested?'':s.Finishing?'Завершаем запись…':s.Message||'')
 text('listen',recording?'Завершить запись':'Записать маршрут')
 $('listen').disabled=s.Single||s.Finishing||(!s.Active&&!p.State)
 text('routeHelp',recording?(s.Auto?'Запись завершится после возврата на базу.':'После уборки завершите запись. Это не остановит робота.'):'Запись сохраняет путь робота и доступные снимки карты. Включите её до уборки, затем запустите уборку на вкладке «Дом».')
 show('routeInfo',count>0)
 text('pointCount',tr('Точек пути')+' · '+count)
 text('routeStamp',(s.Updated||'').slice(0,14))
 text('routeHint',!ok&&!s.Image?'К этой записи нет подходящей карты. Видны только точки пути.':ok?'Включите «Маршрут» на плане квартиры.':'')
}
async function panel(p){
 home(p);routines(p)
 show('guide',!p.Ready)
 const s=p.Stream,v=p.State?.Values||{}
 recordings(p)
 surveyResult(p)
 show('fullPlan',!!p.Plan)
 show('planActions',true)
 text('mapping','')
 const active=v.status===11,paused=v.status===3&&v.task===5,why=whySurvey(p)
 text('why',active||paused?statuses[v.status]:why||'Готов к построению')
 show('prep',!active&&!paused)
 for(const Action of active?['pauseMap','finishMap']:paused?['resumeMap','finishMap']:['survey']){
  choice('mapping',commandNames[Action],()=>{
   const Repeat=Number($('passLimit').value),Extend=$('extend').checked
   if(Action==='survey'){
    if(confirm(tr('Максимум новых объездов')+' · '+Repeat+'\n'+tr('M40 начнёт новый объезд. Карта робота может измениться. Прежний план сохранится на сервере.')+(Repeat>1?'\n'+tr('После возврата M40 может выехать снова автоматически.'):'')+'\n'+tr('Пересоздать карту')+'?'))change('mapping',{Action,Repeat,Extend})
   }else if(confirm(tr(commandNames[Action])+'?'))change('mapping',{Action})
  })
  if(Action==='survey')$('mapping').lastChild.disabled=!!why||!!p.Series?.Running
 }
 text('archives',p.Maps?.length?'':'Сохранённых планов пока нет.')
 for(const Label of p.Maps||[]){
  const title=Label?Label.slice(0,19).replace('_',' '):tr('Исходный план')
  if(Label===p.Current)line('archives',title+' · '+tr('Открыт'))
  else choice('archives',(Label===s.Archived?tr('Снимок M40')+' · ':'')+title,()=>{if(confirm(tr('Открыть этот план для сверки?')))change('select',{Label})})
 }
}
