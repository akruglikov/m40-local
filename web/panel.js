'use strict'
const tool=()=>$('tool').value
const localTools=['zone','draft','boundary','outline','keep','mirror','name']
const roomTools=['rooms','merge','split','name','sendName','boundary']
const polygons=['boundary','outline','keep']
const names={line:'Стена',mop:'Без влажной уборки',rect:'Запретная зона',addcpt:'Ковёр',nocpt:'Исключение ковра',patch:'Граница',mirror:'Зеркало',zone:'Частая зона',draft:'Черновик ковра'}
const commandNames={survey:'Построить новую карту',pauseMap:'Пауза построения',resumeMap:'Продолжить построение',finishMap:'Завершить построение',start:'Уборка квартиры',areas:'Уборка зоны',rooms:'Уборка комнат',dock:'На базу',pause:'Пауза',resume:'Продолжение',wash:'Продолжение промывки'}
let preview=null,scanLoaded='',jobMap=''
const roomIDs=()=>checked('rooms')
function pointLimit(){
 if(polygons.includes(tool()))return 128
 if(['name','sendName','rooms','merge'].includes(tool()))return 0
 return tool()==='mirror'?6:4
}
function boxTool(){return !['line','split','mirror'].includes(tool())}
function resetPreview(){preview=null;text('preview','');updateTool()}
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
 const tips={mirror:'Отметьте два края зеркала, затем точку за зеркалом на дальней границе отражения.',rooms:'Выберите одну или несколько комнат. Перед запуском появится расчёт покрытия.',name:'Выберите одну комнату. Пустое имя вернёт номер.',sendName:'Выберите переименованную комнату. Будут переданы все сохранённые названия.',merge:'Выберите две соседние комнаты.',split:'Выберите комнату и проведите линию через неё двумя касаниями.',line:'Укажите два конца стены.',addcpt:'Укажите два угла ковра. Отправка требует включённого подъёма салфеток.',draft:'Отметьте два угла. Черновик можно отправить позже из списка элементов.'}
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
 if(points.length>=4&&(!boxTool()||points.length>4))shape(polygons.includes(tool())?'polygon':'polyline',{points:points.join(' ')},'selection')
}
function setupEditor(p){
 text('shapes','');text('rooms','')
 for(const [id,label] of Object.entries(p.Rooms||{}))check('rooms',label,id)
 for(const s of p.Shapes||[]){
  const local=['zone','mirror','patch','draft'].includes(s.Kind)
  const title=(names[s.Kind]||s.Kind)+' · '+(s.Label||s.Index+1)
  if(s.Kind==='nocpt')continue
  if(s.Points?.length)choice('shapes','Показать · '+title,()=>{
   $('tool').value=({patch:'outline',draft:'addcpt',zone:'clean',mirror:'mirror'})[s.Kind]||s.Kind
   points=s.Points.slice();resetPreview();draw();$('board').scrollIntoView({block:'center'})
  })
  choice('shapes',(local?'Удалить · ':'Удалить на M40 · ')+title,()=>{
   if(confirm('Удалить '+title+(local?' на сервере?':' на M40? Список зон будет перезаписан по снимку.')))change(local?'edit':'sync',{Hash:p.Hash,Action:local?'remove':s.Kind,Kind:s.Kind,Index:s.Index})
  })
 }
 if(!p.Shapes?.length)text('shapes','Пока нет элементов.')
 $('tool').value='clean';resetPreview()
}
function change(path,body){
 run(async()=>{
  await api(path,body)
  if(path==='edit'||path==='sync'){$('label').value='';points=[];loaded=profile.Plan?.Hash}
  if(['sync','scene','mapping'].includes(path))await new Promise(r=>setTimeout(r,3100))
  await render(await api('state'))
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
 if(localTools.includes(Action))return change('edit',payload)
 if(confirm('Изменить карту на самом M40? Убедитесь, что снимок актуален. Соответствующий список будет заменён. После разделения или объединения понадобится свежий снимок.'))change('sync',payload)
}

const week=['Пн','Вт','Ср','Чт','Пт','Сб','Вс']
week.forEach((day,i)=>check('days',day,i))
$('timed').onchange=()=>show('when',$('timed').checked)
function targets(){
 text('targets','')
 const p=profile.Plan,t=$('jobKind').value
 if(t==='all')return
 if(!profile.Ready)return text('targets','Сначала сверьте план.')
 if(t==='rooms')for(const [id,name] of Object.entries(p.Rooms))check('targets',name,id)
 if(t==='zones')p.Zones.forEach((z,i)=>check('targets',z.Label,i))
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
 text('jobs','');text('clock',p.Storage||'Сервер · '+p.Clock)
 if(jobMap!==p.Plan?.Hash+String(p.Ready)){jobMap=p.Plan?.Hash+String(p.Ready);targets()}
 for(const [Index,j] of (p.Log.Jobs||[]).entries()){
  const mismatch=j.Kind!=='all'&&(!p.Ready||p.Plan?.Hash!==j.Hash)
  line('jobs',j.Label+' · '+(j.Time?j.Time+' '+j.Days.map(d=>week[d]).join(', ')+(j.Enabled?'':' · выключено'):'вручную')+(mismatch?' · план изменился, пересоздайте сценарий':''))
  const req={Index,Revision:rev}
  if(!mismatch)choice('jobs','Запустить сейчас',()=>{if(confirm('Запустить «'+j.Label+'»?'))change('scene',{...req,Action:j.Label})})
  if(j.Time)choice('jobs',j.Enabled?'Выключить':'Включить расписание',()=>{
   if(j.Enabled||confirm('Включить автоматическую уборку?'))change('schedule',{...req,Action:'toggle'})
  })
  choice('jobs','Удалить',()=>{if(confirm('Удалить «'+j.Label+'»?'))change('schedule',{...req,Action:'delete'})})
 }
 text('journal',p.Log.History?.length?'':'Здесь появятся команды и ошибки.')
 for(const e of p.Log.History||[])line('journal',e.When+' · '+(commandNames[e.Message]||e.Message))
}
$('metrics').onclick=()=>run(async()=>{
 const m=await api('metrics')
 text('totals','')
 line('totals',(m.count??'—')+' уборок · '+(m.area??'—')+' м² · '+(m.minutes??'—')+' мин')
 for(const [k,label] of Object.entries({brush:'Основная щётка',side:'Боковая щётка',filter:'Фильтр',mop:'Салфетки',detergent:'Моющее средство'})){
  if(m[k]!=null||m[k+'Hours']!=null)line('totals',label+' · '+(m[k]??'—')+' % · '+(m[k+'Hours']??'—')+' ч')
 }
})
$('listen').onclick=()=>change('stream',{Action:profile.Stream.Active?'stop':'start'})
async function panel(p){
 routines(p)
 show('guide',!p.Ready)
 const s=p.Stream,v=p.State?.Values||{}
 const ok=s.Track?.some(q=>q.Map===p.Plan?.MapID&&q.Step===p.Plan?.Step)
 show('routeToggle',ok)
 text('feed',[s.Message||'Запись запускается вручную и длится до 4 часов.',s.Frames?s.Updated+' · кадров '+s.Frames:'',s.Partial?'Неполная карта · пропусков '+s.Missing:'',s.Track?.length&&!ok?'Маршрут не привязан к текущему плану.':''].filter(Boolean).join(' · '))
 text('listen',s.Active?'Завершить запись':'Начать запись')
 show('scanBox',s.Image)
 if(s.Image&&scanLoaded!==s.Updated){
  const url=URL.createObjectURL(await api('survey'))
  if(scanLoaded)URL.revokeObjectURL($('scan').src)
  $('scan').src=url
  await $('scan').decode()
  scanLoaded=s.Updated
  const svg=$('scanTrack')
  svg.setAttribute('viewBox',[0,0,$('scan').naturalWidth,$('scan').naturalHeight].join(' '))
  svg.replaceChildren()
  if(s.Step){
   let d=''
   for(const q of s.Track||[])d+=(q.Gap||!d?'M':'L')+(q.X-s.Left)/s.Step+' '+(s.Top-q.Y)/s.Step+' '
   const path=document.createElementNS(svg.namespaceURI,'path')
   path.setAttribute('d',d);svg.append(path)
  }
 }
 text('mapping','')
 const active=v.status===11,paused=v.status===3&&v.task===5
 for(const Action of active?['pauseMap','finishMap']:paused?['resumeMap','finishMap']:['survey']){
  choice('mapping',commandNames[Action],()=>{
   if(confirm(commandNames[Action]+(Action==='survey'?'? Робот выедет. Прежний план потребуется сверить заново.':'?')))change('mapping',{Action})
  })
  if(Action==='survey')$('mapping').lastChild.disabled=!s.Connected||!idle()||![6,13].includes(v.status)||v.battery<30||v.washing!==0
 }
 text('archives',p.Maps?.length?'':'Сохранённых планов пока нет.')
 for(const Label of p.Maps||[]){
  const title=Label?Label.slice(0,19).replace('_',' '):'Исходный план'
  if(Label===p.Current)line('archives',title+' · открыт')
  else choice('archives',title,()=>{if(confirm('Открыть этот план для сверки?'))change('select',{Label})})
 }
}
