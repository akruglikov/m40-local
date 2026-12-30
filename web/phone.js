'use strict'
const $=id=>document.getElementById(id)
const key=location.hash.slice(1)||sessionStorage.getItem('m40')
history.replaceState(null,'',location.pathname+location.search)
sessionStorage.setItem('m40',key)
async function call(Action,Label=''){
 const r=await fetch('/api/'+(Action==='cache'?'phone-cache':'phone'),{method:'POST',headers:{Authorization:'Bearer '+key,'Content-Type':'application/json'},body:JSON.stringify({Action,Label})})
 const data=await r.json()
 if(!r.ok)throw Error(data.Error)
 return data
}
function status(s){$('status').textContent=s}
function busy(v){document.querySelectorAll('button').forEach(b=>b.disabled=v)}
async function openMode(mode,link=''){
 busy(true)
 status('Подключаюсь…')
 try{
  const {Active}=await call(mode,link)
  if(!Active)throw Error('Нет доступной сети Wi-Fi.')
  location.replace('/?role='+Active+'#'+key)
 }catch(e){status(e.message);busy(false);window.scrollTo(0,0)}
}
async function cached(){
 const img=await call('cache')
 if(!img.PNG)return
 const bytes=Uint8Array.from(atob(img.PNG),c=>c.charCodeAt(0))
 $('preview').src=URL.createObjectURL(new Blob([bytes],{type:'image/png'}))
 $('date').textContent=img.When?'Снимок от '+img.When:'Карта из памяти телефона'
 $('cached').hidden=false
}
async function start(){
 const info=await call('menu')
 $('network').textContent=info.Wifi?'Wi-Fi':'Без сети'
 $('retry').hidden=false
 if(!info.Wifi){status('Для управления подключитесь к домашнему Wi-Fi. Команды в очередь не ставятся.');return cached()}
 const auto=!location.search
 if(auto&&info.Mode==='server'){
  await openMode('server')
  if($('retry').disabled)return
 }else status('Ищу серверы M40 Local в этой сети…')
 const servers=(await call('search')).Servers||[]
 if(auto&&info.Mode==='direct'&&!servers.length)return openMode('direct')
 if(!auto||info.Mode!=='server')status(servers.length?'Нашёл домашний сервер. Для первой привязки вставьте личную ссылку.':'Сервер не ответил. Можно вставить ссылку вручную или подключиться к роботу напрямую.')
 $('servers').textContent=servers.join(' · ')
 $('resume').hidden=$('forget').hidden=!info.Known
 $('resume').textContent='Мой сервер · '+info.Known
 $('home').hidden=$('local').hidden=false
 if(info.Paired)$('direct').textContent='Продолжить с телефона'
 await cached()
}
$('retry').onclick=()=>location.replace('/phone.html#'+key)
$('resume').onclick=()=>openMode('server')
$('connect').onclick=()=>{
 const link=$('secret').value.trim()
 $('secret').value=''
 if(link)openMode('server',link)
 else $('secret').focus()
}
$('direct').onclick=()=>{
 if(confirm('Убедитесь, что другой сервер не управляет роботом. Продолжить с телефона?'))openMode('direct')
}
$('forget').onclick=async()=>{
 if(!confirm('Для нового подключения понадобится личная ссылка. Забыть сервер?'))return
 await call('forget');location.replace('/phone.html?choose#'+key)
}
start().catch(()=>{status('Не удалось открыть профиль. Перезапустите приложение.')})