// ---- ВРЕМЕННЫЙ МОК АВТОРИЗАЦИИ (admin / admin) — удалить при подключении бэкенда ----
const AUTH_MOCK=true;
function mockAuthResponse(url,opts){
 if(!AUTH_MOCK||!url.startsWith('/api/auth/'))return null;
 const ok=(body,status)=>new Response(JSON.stringify(body),{status:status||200,headers:{'Content-Type':'application/json'}});
 if(url.startsWith('/api/auth/login')){
  let c={};try{c=JSON.parse((opts&&opts.body)||'{}')}catch(e){}
  if(c.username==='admin'&&c.password==='admin'){sessionStorage.setItem('mockAuth','1');return ok({username:'admin'})}
  return ok({error:'Неверный логин или пароль.'},401);
 }
 if(url.startsWith('/api/auth/logout')){sessionStorage.removeItem('mockAuth');return ok({})}
 if(url.startsWith('/api/auth/me'))return sessionStorage.getItem('mockAuth')?ok({username:'admin'}):ok({error:'unauthorized'},401);
 return null;
}

// ---- единая обёртка над fetch: cookie идут автоматически, 401 => разлогин ----
async function apiFetch(url,options){
 const opts=Object.assign({credentials:'same-origin'},options||{});
 const mocked=mockAuthResponse(url,opts);
 if(mocked)return mocked;
 let res;
 try{
  res=await fetch(url,opts);
 }catch(e){
  throw new Error('Сервер недоступен. Проверьте соединение.');
 }
 if(res.status===401&&!opts.skipAuthRedirect){showLoginScreen();throw new Error('unauthorized')}
 return res;
}

// ---- экраны авторизации ----
function showLoginScreen(msg){
 document.getElementById('appRoot').hidden=true;
 const gate=document.getElementById('authGate');
 gate.classList.add('visible');
 const err=document.getElementById('loginError');
 if(msg){err.textContent=msg;err.style.display='block'}else{err.style.display='none'}
 document.getElementById('loginPassword').value='';
}
function showApp(){
 document.getElementById('authGate').classList.remove('visible');
 document.getElementById('appRoot').hidden=false;
}
async function doLogin(e){
 e.preventDefault();
 const btn=document.getElementById('loginSubmit'),err=document.getElementById('loginError');
 err.style.display='none';btn.disabled=true;
 try{
  const res=await apiFetch('/api/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},skipAuthRedirect:true,body:JSON.stringify({username:document.getElementById('loginUsername').value.trim(),password:document.getElementById('loginPassword').value})});
  if(!res.ok){
   const data=await res.json().catch(()=>null);
   err.textContent=(data&&(data.error||data.detail))||(res.status===401?'Неверный логин или пароль.':'Не удалось войти.');
   err.style.display='block';
   return false;
  }
  document.getElementById('loginPassword').value='';
  showApp();
 }catch(ex){
  err.textContent=ex.message||'Не удалось войти.';err.style.display='block';
 }finally{btn.disabled=false}
 return false;
}
async function doLogout(){
 try{await apiFetch('/api/auth/logout',{method:'POST',skipAuthRedirect:true})}catch(e){}
 showLoginScreen();
}
async function checkAuth(){
 try{
  const res=await apiFetch('/api/auth/me',{skipAuthRedirect:true});
  if(res.ok){showApp();return}
 }catch(e){}
 showLoginScreen();
}
document.addEventListener('DOMContentLoaded',checkAuth);

const navs=['groups','companies','accounts','banks','statements','history'];
function section(name,btn){
 document.querySelectorAll('.nav-btn').forEach(x=>x.classList.remove('active'));btn.classList.add('active');
 navs.forEach(n=>document.getElementById(n+'Nav').hidden=n!==name);
 document.querySelectorAll('.panel').forEach(x=>x.classList.remove('active'));
 document.getElementById('welcome').classList.add('active');
}
function show(id){document.querySelectorAll('.panel').forEach(x=>x.classList.remove('active'));document.getElementById('welcome').classList.remove('active');document.getElementById(id).classList.add('active')}
function openGroup(groupId){
 const btn=[...document.querySelectorAll('.nav-btn')].find(x=>x.textContent.trim()==='Компании');
 section('companies',btn);
 Promise.all([loadGroups(),loadCompanies(groupId)]).then(()=>{
  document.getElementById('companyFilter').value=groupId;
  show('companies-view');
 });
}
function showCompanies(id){Promise.all([loadGroups(),loadCompanies()]).then(()=>show(id))}
function filterCompanies(){const v=document.getElementById('companyFilter').value;loadCompanies(v||null)}
function openCompanyAccounts(ownerId){
 const btn=[...document.querySelectorAll('.nav-btn')].find(x=>x.textContent.trim()==='Счета');
 section('accounts',btn);
 showAccounts('accounts-view').then(()=>{
  document.getElementById('accountOwnerFilter').value=ownerId;
  onAccountFilterChange();
 });
}
function picked(f){if(!f)return;const n=document.getElementById('fileName'),st=document.getElementById('status');if(n)n.textContent=f.name;if(st)st.textContent='Файл выбран. Готов к импорту.'}
(function(){const drop=document.getElementById('drop'),file=document.getElementById('file');if(!drop||!file)return;file.addEventListener('change',e=>picked(e.target.files[0]));['dragenter','dragover'].forEach(e=>drop.addEventListener(e,x=>{x.preventDefault();drop.classList.add('over')}));['dragleave','drop'].forEach(e=>drop.addEventListener(e,x=>{x.preventDefault();drop.classList.remove('over')}));drop.addEventListener('drop',e=>picked(e.dataTransfer.files[0]));})();

let banksCache=[];
function showBanks(id){loadBanks().then(()=>show(id))}
async function loadBanks(){
 const res=await apiFetch('/api/banks');
 banksCache=(await res.json())||[];
 renderBanksView();renderBanksEditSelect();renderBanksDeleteSelect();
 return banksCache;
}
function renderBanksView(){
 const list=document.getElementById('banksList');
 list.innerHTML='';
 banksCache.forEach(b=>{
  const div=document.createElement('div');
  div.className='row';
  div.innerHTML='<b>'+b.name+'</b>'+(b.bik?'<span class="small">БИК: '+b.bik+'</span>':'');
  list.appendChild(div);
 });
}
function renderBanksEditSelect(){
 const sel=document.getElementById('editBankSelect');
 sel.innerHTML='<option value="">Выберите банк</option>'+banksCache.map(b=>`<option value="${b.id}">${b.name}</option>`).join('');
 document.getElementById('editBankForm').style.display='none';
 document.getElementById('editBankError').style.display='none';
}
function renderBanksDeleteSelect(){
 const sel=document.getElementById('deleteBankSelect');
 sel.innerHTML='<option value="">Выберите существующий банк</option>'+banksCache.map(b=>`<option value="${b.id}">${b.name}</option>`).join('');
}
function loadBankForEdit(){
 const id=document.getElementById('editBankSelect').value;
 const form=document.getElementById('editBankForm');
 document.getElementById('editBankError').style.display='none';
 if(!id){form.style.display='none';return}
 const b=banksCache.find(x=>String(x.id)===id);
 if(!b)return;
 document.getElementById('editBankName').value=b.name;
 document.getElementById('editBankBik').value=b.bik||'';
 form.style.display='block';
}
async function createBank(){
 const err=document.getElementById('bankAddError');
 err.style.display='none';
 const body={name:document.getElementById('bankAddName').value.trim(),bik:document.getElementById('bankAddBik').value.trim()||null};
 const res=await apiFetch('/api/banks',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  err.textContent=data.error||'Ошибка запроса.';err.style.display='block';
  return;
 }
 document.getElementById('bankAddName').value='';
 document.getElementById('bankAddBik').value='';
 await loadBanks();
}
async function saveBankChanges(){
 const id=document.getElementById('editBankSelect').value, error=document.getElementById('editBankError');
 error.style.display='none';
 if(!id){error.textContent='Сначала выберите банк.';error.style.display='block';return}
 const body={name:document.getElementById('editBankName').value.trim(),bik:document.getElementById('editBankBik').value.trim()||null};
 const res=await apiFetch('/api/banks/'+id,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  error.textContent=data.error||'Ошибка запроса.';error.style.display='block';
  return;
 }
 await loadBanks();
 error.textContent='Изменения сохранены.';error.style.display='block';
}
function openDeleteBankConfirm(){
 const s=document.getElementById('deleteBankSelect'),id=s.value;
 if(!id){alert('Сначала выберите банк.');return}
 const b=banksCache.find(x=>String(x.id)===id);
 document.getElementById('deleteBankText').textContent='Вы действительно хотите удалить банк «'+(b?b.name:'')+'»?';
 document.getElementById('deleteBankModal').style.display='flex';
}
function closeDeleteBankConfirm(){document.getElementById('deleteBankModal').style.display='none'}
async function confirmDeleteBank(){
 const s=document.getElementById('deleteBankSelect'),id=s.value;
 if(!id)return;
 const res=await apiFetch('/api/banks/'+id,{method:'DELETE'});
 closeDeleteBankConfirm();
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка удаления.'}));
  alert(data.error||'Ошибка удаления.');
  return;
 }
 s.value='';
 await loadBanks();
}

// --- Просмотр выписок: группа -> (компания) -> (счёт) -> тип счёта -> период ---
let statementsPage=1;
const statementsPageSize=20;

// сумма хранится в копейках - отображаем рублями и копейками через запятую,
// с разделением тысяч рублей пробелом (например, 150000 -> "1 500,00")
function formatKopecks(amount){
 const value=amount||0;
 const negative=value<0;
 const abs=Math.abs(value);
 const rub=Math.floor(abs/100);
 const kop=abs%100;
 const rubStr=String(rub).replace(/\B(?=(\d{3})+(?!\d))/g,' ');
 return (negative?'-':'')+rubStr+','+String(kop).padStart(2,'0');
}

async function showStatementsView(){
 await Promise.all([loadGroups(),loadCompanies()]);
 const groupSel=document.getElementById('statementGroup');
 groupSel.innerHTML='<option value="">Выберите группу</option>'+groupsCache.map(g=>`<option value="${g.id}">${g.name}</option>`).join('');
 groupSel.value='';
 renderStatementCompanies();
 resetStatementAccounts();
 document.getElementById('statementViewError').style.display='none';
 document.getElementById('statementResultWrap').style.display='none';
 show('statements-view');
}
function renderStatementCompanies(){
 const groupId=document.getElementById('statementGroup').value;
 const list=groupId?companiesCache.filter(c=>String(c.group_id)===groupId):companiesCache;
 const sel=document.getElementById('statementCompany');
 sel.innerHTML='<option value="">Все компании</option>'+list.map(c=>`<option value="${c.id}">${displayCompanyName(c)}</option>`).join('');
 sel.value='';
}
function onStatementGroupChange(){
 renderStatementCompanies();
 resetStatementAccounts();
}
function resetStatementAccounts(){
 const sel=document.getElementById('statementAccount');
 sel.innerHTML='<option value="">Все счета</option>';
 sel.value='';
 sel.disabled=true;
}
async function onStatementCompanyChange(){
 const ownerId=document.getElementById('statementCompany').value;
 resetStatementAccounts();
 if(!ownerId)return;
 const res=await apiFetch('/api/accounts?owner_id='+ownerId+'&page_size=1000');
 const data=await res.json();
 const sel=document.getElementById('statementAccount');
 (data.items||[]).forEach(a=>{
  const o=document.createElement('option');
  o.value=a.id;o.textContent=a.number+' — '+a.bank_name;
  sel.appendChild(o);
 });
 sel.disabled=false;
}

function validateStatementFilters(){
 const err=document.getElementById('statementViewError');
 err.style.display='none';
 const group=document.getElementById('statementGroup').value;
 const kind=document.getElementById('statementAccountKind').value;
 const from=document.getElementById('statementDateFrom').value;
 const to=document.getElementById('statementDateTo').value;
 if(!group||!kind||!from||!to){
  err.textContent='Заполните группу, тип счёта, дату начала и дату окончания.';
  err.style.display='block';
  return false;
 }
 if(from>to){
  err.textContent='Дата начала не может быть позже даты окончания.';
  err.style.display='block';
  return false;
 }
 return true;
}

function viewStatements(){
 if(!validateStatementFilters())return;
 statementsPage=1;
 loadStatementsPage();
}

async function loadStatementsPage(){
 const params=new URLSearchParams();
 params.set('group_id',document.getElementById('statementGroup').value);
 const company=document.getElementById('statementCompany').value;
 if(company)params.set('company_id',company);
 const account=document.getElementById('statementAccount').value;
 if(account)params.set('account_id',account);
 params.set('account_type',document.getElementById('statementAccountKind').value);
 params.set('date_from',document.getElementById('statementDateFrom').value);
 params.set('date_to',document.getElementById('statementDateTo').value);
 params.set('page',statementsPage);
 params.set('page_size',statementsPageSize);

 const res=await apiFetch('/api/statements?'+params.toString());
 const data=await res.json().catch(()=>null);
 if(!res.ok){
  const err=document.getElementById('statementViewError');
  err.textContent=(data&&data.error)||'Ошибка запроса.';
  err.style.display='block';
  document.getElementById('statementResultWrap').style.display='none';
  return;
 }
 renderStatementResult(data);
}

function renderStatementResult(data){
 const isTransit=document.getElementById('statementAccountKind').value==='transit';
 const items=data.items||[];
 const totals=data.totals||{};

 const headCols=['Дата','№ документа','Контрагент','Дебет','Кредит','Назначение платежа'];
 if(isTransit)headCols.push('Валюта','Дебет ₽','Кредит ₽');

 let html='<thead><tr>'+headCols.map(h=>'<th>'+h+'</th>').join('')+'</tr></thead><tbody>';
 if(!items.length){
  html+='<tr><td colspan="'+headCols.length+'" class="muted">Операции не найдены.</td></tr>';
 }else{
  items.forEach(it=>{
   html+='<tr>'+
    '<td>'+it.date+'</td>'+
    '<td>'+(it.document_number||'')+'</td>'+
    '<td>'+(it.counterparty_name||'')+'</td>'+
    '<td>'+formatKopecks(it.debit_amount)+'</td>'+
    '<td>'+formatKopecks(it.credit_amount)+'</td>'+
    '<td>'+(it.purpose||'')+'</td>'+
    (isTransit?('<td>'+(it.currency||'')+'</td><td>'+formatKopecks(it.rur_debit_amount)+'</td><td>'+formatKopecks(it.rur_credit_amount)+'</td>'):'')+
   '</tr>';
  });
 }
 html+='</tbody><tfoot><tr class="statement-totals-row"><td colspan="3">Итого</td><td>'+formatKopecks(totals.debit_amount)+'</td><td>'+formatKopecks(totals.credit_amount)+'</td><td></td>'+
  (isTransit?('<td></td><td>'+formatKopecks(totals.rur_debit_amount)+'</td><td>'+formatKopecks(totals.rur_credit_amount)+'</td>'):'')+
  '</tr></tfoot>';
 document.getElementById('statementTable').innerHTML=html;

 const diff=document.getElementById('statementDifference');
 diff.textContent='Разница: '+formatKopecks(totals.difference)+(isTransit?' · Разница (₽): '+formatKopecks(totals.rur_difference):'');

 document.getElementById('statementResultWrap').style.display='block';
 renderStatementPagination(data);
}

function renderStatementPagination(data){
 const el=document.getElementById('statementPagination');
 el.innerHTML='';
 if(!data.total)return;
 const pageSize=data.page_size||statementsPageSize;
 const totalPages=Math.max(1,Math.ceil(data.total/pageSize));

 const prev=document.createElement('button');
 prev.className='action';prev.type='button';prev.textContent='← Назад';
 prev.disabled=data.page<=1;
 prev.onclick=()=>{statementsPage=data.page-1;loadStatementsPage()};

 const info=document.createElement('span');
 info.className='small';info.style.margin='0 14px';
 info.textContent='Страница '+data.page+' из '+totalPages+' (всего операций: '+data.total+')';

 const next=document.createElement('button');
 next.className='action';next.type='button';next.textContent='Вперёд →';
 next.disabled=data.page>=totalPages;
 next.onclick=()=>{statementsPage=data.page+1;loadStatementsPage()};

 el.appendChild(prev);el.appendChild(info);el.appendChild(next);
}
// --- Импорт выписок: drag&drop-очередь + пауза на диалог "новый счёт" ---
let statementImportQueue=[];
let statementImportActive=false;
let statementImportCurrentSessionId=null;

function setupStatementImportDropZone(){
 const zone=document.getElementById('statementDropZone');
 const input=document.getElementById('statementFileInput');
 if(!zone||!input)return;

 function enqueue(fileList){
  const files=[...fileList].filter(Boolean);
  if(!files.length)return;
  statementImportQueue.push(...files);
  document.getElementById('statementFileName').textContent=
   statementImportQueue.length===1?statementImportQueue[statementImportQueue.length-1].name:(statementImportQueue.length+' файл(ов) в очереди');
  processStatementImportQueue();
 }

 input.addEventListener('change',()=>{enqueue(input.files);input.value=''});
 ['dragenter','dragover'].forEach(t=>zone.addEventListener(t,e=>{e.preventDefault();e.stopPropagation();zone.classList.add('dragover')}));
 ['dragleave','drop'].forEach(t=>zone.addEventListener(t,e=>{e.preventDefault();e.stopPropagation();zone.classList.remove('dragover')}));
 zone.addEventListener('drop',e=>enqueue(e.dataTransfer.files));
}
document.addEventListener('DOMContentLoaded',setupStatementImportDropZone);

async function processStatementImportQueue(){
 if(statementImportActive||!statementImportQueue.length)return;
 statementImportActive=true;
 const file=statementImportQueue.shift();
 document.getElementById('statementImportStatus').textContent='Обрабатывается: '+file.name+'…';

 const form=new FormData();
 form.append('file',file,file.name);
 try{
  const res=await apiFetch('/api/statements/import',{method:'POST',body:form});
  const data=await res.json().catch(()=>null);
  if(!res.ok){
   logStatementImportReport({filename:file.name,error:(data&&data.error)||'Ошибка импорта.'});
   statementImportActive=false;
   afterStatementImportStep();
   return;
  }
  await handleStatementImportOutcome(data);
 }catch(e){
  logStatementImportReport({filename:file.name,error:'Сетевая ошибка при импорте.'});
  statementImportActive=false;
  afterStatementImportStep();
 }
}

function afterStatementImportStep(){
 document.getElementById('statementImportStatus').textContent=
  statementImportQueue.length?'Ожидание следующего файла в очереди…':'Импорт завершён.';
 processStatementImportQueue();
}

async function handleStatementImportOutcome(data){
 if(data&&data.session_id){
  statementImportCurrentSessionId=data.session_id;
  await showStatementAccountDialog(data);
  return;
 }
 logStatementImportReport(data);
 statementImportActive=false;
 afterStatementImportStep();
}

function logStatementImportReport(report){
 const log=document.getElementById('statementImportReportsLog');
 if(!log||!report)return;
 const row=document.createElement('div');
 row.className='log';
 const status=report.cancelled?'Отменён':(report.error?'Ошибка':'Успешно');
 const details=report.error?report.error:('Сохранено строк: '+(report.rows_inserted||0));
 row.innerHTML='<span class="muted">'+(report.filename||'')+'</span><b>'+status+'</b><span>'+details+'</span>';
 log.prepend(row);
}

async function sendStatementImportResolve(decision){
 const sessionId=statementImportCurrentSessionId;
 const res=await apiFetch('/api/statements/import/'+sessionId+'/resolve',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(decision)});
 if(res.status===404){
  const data=await res.json().catch(()=>({error:'Сессия импорта не найдена или устарела, загрузите файл заново'}));
  showNotice(data.error||'Сессия импорта устарела.',true);
  statementImportQueue=[];
  statementImportCurrentSessionId=null;
  statementImportActive=false;
  document.getElementById('statementFileInput').value='';
  document.getElementById('statementFileName').textContent='Файл не выбран';
  document.getElementById('statementImportStatus').textContent='Сессия импорта устарела. Загрузите файл заново.';
  return;
 }
 const data=await res.json().catch(()=>null);
 statementImportCurrentSessionId=null;
 if(!res.ok){
  showNotice((data&&data.error)||'Ошибка импорта.',true);
  statementImportActive=false;
  afterStatementImportStep();
  return;
 }
 await handleStatementImportOutcome(data);
}

// --- Диалог "новый счёт" ---
async function showStatementAccountDialog(pause){
 await Promise.all([loadCompanies(),loadBanks()]); // всегда свежие списки владельцев/банков
 document.getElementById('statementAccountPrompt').textContent=
  'Счёт «'+pause.account_number+'» не найден в базе. Добавить?';
 const hints=[];
 if(pause.bank_hint)hints.push('Судя по формату файла, вероятный банк: '+pause.bank_hint);
 if(pause.owner_hint)hints.push('Судя по выписке, вероятный владелец: '+pause.owner_hint);
 document.getElementById('statementAccountHints').textContent=hints.join(' · ');

 const ownerSel=document.getElementById('statementAccountOwner');
 ownerSel.innerHTML='<option value="">Выберите владельца</option>'+companiesCache.map(c=>`<option value="${c.id}">${displayCompanyName(c)}</option>`).join('');
 ownerSel.value='';
 const bankSel=document.getElementById('statementAccountBank');
 bankSel.innerHTML='<option value="">Выберите банк</option>'+banksCache.map(b=>`<option value="${b.id}">${b.name}</option>`).join('');
 bankSel.value='';
 document.getElementById('statementAccountNumber').value=pause.account_number;
 document.getElementById('statementAccountTransit').checked=false;
 document.getElementById('statementAccountError').style.display='none';
 document.getElementById('statementAccountModal').style.display='flex';
}
async function statementAccountCancel(){
 document.getElementById('statementAccountModal').style.display='none';
 await sendStatementImportResolve({action:'cancel'});
}
async function statementAccountCreate(){
 const err=document.getElementById('statementAccountError');
 err.style.display='none';
 const ownerId=document.getElementById('statementAccountOwner').value;
 const bankId=document.getElementById('statementAccountBank').value;
 if(!ownerId||!bankId){err.textContent='Выберите владельца и банк.';err.style.display='block';return}
 const decision={
  action:'create',
  owner_id:parseInt(ownerId,10),
  bank_id:parseInt(bankId,10),
  is_transit:document.getElementById('statementAccountTransit').checked,
 };
 document.getElementById('statementAccountModal').style.display='none';
 await sendStatementImportResolve(decision);
}

function openDeleteGroupConfirm(){const s=document.getElementById('deleteGroupSelect');if(!s.value){alert('Сначала выберите группу.');return}document.getElementById('deleteGroupConfirmInput').value='';document.getElementById('deleteGroupError').style.display='none';document.getElementById('deleteGroupModal').style.display='flex';setTimeout(()=>document.getElementById('deleteGroupConfirmInput').focus(),50)}function closeDeleteGroupConfirm(){document.getElementById('deleteGroupModal').style.display='none'}async function confirmDeleteGroup(){const i=document.getElementById('deleteGroupConfirmInput'),e=document.getElementById('deleteGroupError');if(i.value.trim().toLowerCase()!=='удалить'){e.textContent='Введите слово «удалить» для подтверждения.';e.style.display='block';i.focus();return}const s=document.getElementById('deleteGroupSelect'),id=s.value;const res=await apiFetch('/api/groups/'+id,{method:'DELETE'});if(!res.ok){const data=await res.json().catch(()=>({error:'Ошибка удаления.'}));e.textContent=data.error||'Ошибка удаления.';e.style.display='block';return}closeDeleteGroupConfirm();s.value='';await loadGroups()}

let groupsCache=[];
function showGroups(id){loadGroups().then(()=>show(id))}
async function loadGroups(){
 const res=await apiFetch('/api/groups');
 groupsCache=(await res.json())||[];
 renderGroupsView();renderGroupsEditSelect();renderGroupsDeleteSelect();renderGroupSelectsForCompanies();
 return groupsCache;
}
function renderGroupsView(){
 const list=document.getElementById('groupsList');
 list.innerHTML='';
 groupsCache.forEach(g=>{
  const btn=document.createElement('button');
  btn.className='row clickable';
  btn.innerHTML=g.name+' <b>→</b>';
  btn.onclick=()=>openGroup(g.id);
  list.appendChild(btn);
 });
}
function renderGroupsEditSelect(){
 const sel=document.getElementById('groupEditSelect');
 sel.innerHTML='<option value="">Выберите группу</option>'+groupsCache.map(g=>`<option value="${g.id}">${g.name}</option>`).join('');
 document.getElementById('groupEditName').value='';
 document.getElementById('groupEditError').style.display='none';
}
function renderGroupsDeleteSelect(){
 const sel=document.getElementById('deleteGroupSelect');
 sel.innerHTML='<option value="">Выберите группу</option>'+groupsCache.map(g=>`<option value="${g.id}">${g.name}</option>`).join('');
}
function loadGroupForEdit(){
 const id=document.getElementById('groupEditSelect').value;
 const g=groupsCache.find(x=>String(x.id)===id);
 document.getElementById('groupEditName').value=g?g.name:'';
 document.getElementById('groupEditError').style.display='none';
}
async function createGroup(){
 const input=document.getElementById('groupAddName'),err=document.getElementById('groupAddError');
 err.style.display='none';
 const res=await apiFetch('/api/groups',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:input.value.trim()})});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  err.textContent=data.error||'Ошибка запроса.';err.style.display='block';
  return;
 }
 input.value='';
 await loadGroups();
}
async function saveGroupEdit(){
 const id=document.getElementById('groupEditSelect').value,err=document.getElementById('groupEditError');
 err.style.display='none';
 if(!id){err.textContent='Сначала выберите группу.';err.style.display='block';return}
 const name=document.getElementById('groupEditName').value.trim();
 const res=await apiFetch('/api/groups/'+id,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify({name})});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  err.textContent=data.error||'Ошибка запроса.';err.style.display='block';
  return;
 }
 await loadGroups();
 err.textContent='Изменения сохранены.';err.style.display='block';
}

let companiesCache=[];
function displayCompanyName(c){
 return c.is_individual?'ИП '+[c.last_name,c.first_name,c.middle_name].filter(Boolean).join(' '):c.company_name;
}
function renderGroupSelectsForCompanies(){
 const options=groupsCache.map(g=>`<option value="${g.id}">${g.name}</option>`).join('');
 const filter=document.getElementById('companyFilter');
 if(!filter)return;
 const cur=filter.value;
 filter.innerHTML='<option value="">Все группы</option>'+options;
 filter.value=cur;
 document.getElementById('companyGroup').innerHTML='<option value="">Выберите группу</option>'+options;
 document.getElementById('editCompanyGroup').innerHTML='<option value="">Выберите группу</option>'+options;
}
async function loadCompanies(groupId){
 const url='/api/companies'+(groupId?('?group_id='+groupId):'');
 const res=await apiFetch(url);
 companiesCache=(await res.json())||[];
 renderCompaniesView();renderCompaniesEditSelect();renderCompaniesDeleteSelect();
 return companiesCache;
}
function renderCompaniesView(){
 const list=document.getElementById('companyList');
 list.innerHTML='';
 companiesCache.forEach(c=>{
  const div=document.createElement('div');
  div.className='row company clickable';
  div.innerHTML='<b>'+displayCompanyName(c)+'</b><span class="small">'+(c.is_individual?'ИП':'ООО')+' · '+c.group_name+' → Счета</span>';
  div.onclick=()=>openCompanyAccounts(c.id);
  list.appendChild(div);
 });
}
function renderCompaniesEditSelect(){
 const sel=document.getElementById('editCompanySelect');
 sel.innerHTML='<option value="">Выберите компанию</option>'+companiesCache.map(c=>`<option value="${c.id}">${displayCompanyName(c)}</option>`).join('');
 document.getElementById('editCompanyForm').style.display='none';
 document.getElementById('editCompanyError').style.display='none';
}
function renderCompaniesDeleteSelect(){
 const sel=document.getElementById('deleteCompanySelect');
 sel.innerHTML='<option value="">Выберите компанию</option>'+companiesCache.map(c=>`<option value="${c.id}">${displayCompanyName(c)}</option>`).join('');
}
function loadCompanyForEdit(){
 const id=document.getElementById('editCompanySelect').value, form=document.getElementById('editCompanyForm'), err=document.getElementById('editCompanyError');
 err.style.display='none';
 if(!id){form.style.display='none';return}
 const c=companiesCache.find(x=>String(x.id)===id);
 if(!c)return;
 document.getElementById('editLastName').value=c.last_name||'';
 document.getElementById('editFirstName').value=c.first_name||'';
 document.getElementById('editMiddleName').value=c.middle_name||'';
 document.getElementById('editCompanyName').value=c.company_name||'';
 document.getElementById('editCompanyGroup').value=c.group_id;
 form.style.display='block';
}
async function createCompany(){
 const err=document.getElementById('companyFormError');
 err.style.display='none';
 const groupId=document.getElementById('companyGroup').value;
 const body={
  group_id:groupId?parseInt(groupId,10):0,
  last_name:document.getElementById('companyLastName').value.trim(),
  first_name:document.getElementById('companyFirstName').value.trim(),
  middle_name:document.getElementById('companyMiddleName').value.trim(),
  company_name:document.getElementById('companyName').value.trim(),
 };
 const res=await apiFetch('/api/companies',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  err.textContent=data.error||'Ошибка запроса.';err.style.display='block';
  return;
 }
 document.getElementById('companyLastName').value='';
 document.getElementById('companyFirstName').value='';
 document.getElementById('companyMiddleName').value='';
 document.getElementById('companyName').value='';
 document.getElementById('companyGroup').value='';
 await loadCompanies();
}
async function saveCompanyChanges(){
 const id=document.getElementById('editCompanySelect').value, err=document.getElementById('editCompanyError');
 err.style.display='none';
 if(!id){err.textContent='Сначала выберите компанию.';err.style.display='block';return}
 const groupId=document.getElementById('editCompanyGroup').value;
 const body={
  group_id:groupId?parseInt(groupId,10):0,
  last_name:document.getElementById('editLastName').value.trim(),
  first_name:document.getElementById('editFirstName').value.trim(),
  middle_name:document.getElementById('editMiddleName').value.trim(),
  company_name:document.getElementById('editCompanyName').value.trim(),
 };
 const res=await apiFetch('/api/companies/'+id,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  err.textContent=data.error||'Ошибка запроса.';err.style.display='block';
  return;
 }
 await loadCompanies();
 err.textContent='Изменения сохранены.';err.style.display='block';
}
function openDeleteCompanyConfirm(){
 const s=document.getElementById('deleteCompanySelect'),id=s.value;
 if(!id){alert('Сначала выберите компанию.');return}
 const c=companiesCache.find(x=>String(x.id)===id);
 document.getElementById('deleteCompanyText').textContent='Вы действительно хотите удалить компанию «'+(c?displayCompanyName(c):'')+'»?';
 document.getElementById('deleteCompanyModal').style.display='flex';
}
function closeDeleteCompanyConfirm(){document.getElementById('deleteCompanyModal').style.display='none'}
async function confirmDeleteCompany(){
 const s=document.getElementById('deleteCompanySelect'),id=s.value;
 if(!id)return;
 const res=await apiFetch('/api/companies/'+id,{method:'DELETE'});
 closeDeleteCompanyConfirm();
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка удаления.'}));
  alert(data.error||'Ошибка удаления.');
  return;
 }
 s.value='';
 await loadCompanies();
}

let accountsPage=1;
const accountsPageSize=20;
let accountEditItems=[];
let accountDeleteItems=[];

// стилизованное уведомление вместо window.alert() (тот же паттерн модалок,
// что и подтверждение удаления) - для успеха/ошибки операций со счетами и импорта
function showNotice(message,isError){
 document.getElementById('noticeModalTitle').textContent=isError?'Ошибка':'Готово';
 const text=document.getElementById('noticeModalMessage');
 text.textContent=message;
 text.className=isError?'modal-error':'hint';
 document.getElementById('noticeModal').style.display='flex';
}
function closeNotice(){document.getElementById('noticeModal').style.display='none'}

async function showAccounts(id){
 await Promise.all([loadCompanies(),loadBanks(),loadGroups()]);
 renderAccountOwnerBankSelects();
 if(id==='accounts-view'){accountsPage=1;await loadAccountsView()}
 show(id);
}
function renderAccountOwnerBankSelects(){
 const ownerOptions=companiesCache.map(c=>`<option value="${c.id}">${displayCompanyName(c)}</option>`).join('');
 const bankOptions=banksCache.map(b=>`<option value="${b.id}">${b.name}</option>`).join('');

 const ownerFilter=document.getElementById('accountOwnerFilter');
 if(ownerFilter){const cur=ownerFilter.value;ownerFilter.innerHTML='<option value="">Все владельцы</option>'+ownerOptions;ownerFilter.value=cur}
 const bankFilter=document.getElementById('accountBankFilter');
 if(bankFilter){const cur=bankFilter.value;bankFilter.innerHTML='<option value="">Все банки</option>'+bankOptions;bankFilter.value=cur}

 ['accountAddOwner','accountEditOwner','accountDeleteOwner'].forEach(id=>{
  const sel=document.getElementById(id);
  if(!sel)return;
  const cur=sel.value;
  sel.innerHTML='<option value="">Выберите владельца</option>'+ownerOptions;
  sel.value=cur;
 });
 const addBank=document.getElementById('accountAddBank');
 if(addBank){const cur=addBank.value;addBank.innerHTML='<option value="">Выберите банк</option>'+bankOptions;addBank.value=cur}
}

function onAccountFilterChange(){accountsPage=1;loadAccountsView()}

async function loadAccountsView(){
 const owner=document.getElementById('accountOwnerFilter').value;
 const bank=document.getElementById('accountBankFilter').value;
 const params=new URLSearchParams();
 if(owner)params.set('owner_id',owner);
 if(bank)params.set('bank_id',bank);
 params.set('page',accountsPage);
 params.set('page_size',accountsPageSize);
 const res=await apiFetch('/api/accounts?'+params.toString());
 const data=await res.json();
 renderAccountsList(data);
}

function renderAccountsList(data){
 const list=document.getElementById('accountList');
 list.innerHTML='';
 (data.items||[]).forEach(a=>{
  const div=document.createElement('div');
  div.className='row';
  div.innerHTML='<b>'+a.number+'</b><span class="small">'+a.owner_display_name+' · '+a.bank_name+(a.is_transit?' · транзитный':'')+'</span>';
  list.appendChild(div);
 });
 renderAccountsPagination(data);
}

function renderAccountsPagination(data){
 const el=document.getElementById('accountPagination');
 if(!el)return;
 el.innerHTML='';
 if(!data.total){el.textContent='Счета не найдены.';return}
 const pageSize=data.page_size||accountsPageSize;
 const totalPages=Math.max(1,Math.ceil(data.total/pageSize));

 const prev=document.createElement('button');
 prev.className='action';prev.type='button';prev.textContent='← Назад';
 prev.disabled=data.page<=1;
 prev.onclick=()=>{accountsPage=data.page-1;loadAccountsView()};

 const info=document.createElement('span');
 info.className='small';info.style.margin='0 14px';
 info.textContent='Страница '+data.page+' из '+totalPages+' (всего счетов: '+data.total+')';

 const next=document.createElement('button');
 next.className='action';next.type='button';next.textContent='Вперёд →';
 next.disabled=data.page>=totalPages;
 next.onclick=()=>{accountsPage=data.page+1;loadAccountsView()};

 el.appendChild(prev);el.appendChild(info);el.appendChild(next);
}

async function createAccount(){
 const ownerId=document.getElementById('accountAddOwner').value;
 const bankId=document.getElementById('accountAddBank').value;
 const number=document.getElementById('accountAddNumber').value.trim();
 const isTransit=document.getElementById('accountAddTransit').checked;
 const body={owner_id:ownerId?parseInt(ownerId,10):0,bank_id:bankId?parseInt(bankId,10):0,number,is_transit:isTransit};
 const res=await apiFetch('/api/accounts',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  showNotice(data.error||'Ошибка запроса.',true);
  return;
 }
 document.getElementById('accountAddOwner').value='';
 document.getElementById('accountAddBank').value='';
 document.getElementById('accountAddNumber').value='';
 document.getElementById('accountAddTransit').checked=false;
 showNotice('Счёт добавлен');
}

async function loadAccountsForEdit(){
 const ownerId=document.getElementById('accountEditOwner').value;
 const choice=document.getElementById('accountEditChoice');
 const form=document.getElementById('accountEditForm');
 const select=document.getElementById('accountEditSelect');
 select.innerHTML='<option value="">Выберите счёт</option>';
 form.style.display='none';
 if(!ownerId){choice.style.display='none';return}
 const res=await apiFetch('/api/accounts?owner_id='+ownerId+'&page_size=1000');
 const data=await res.json();
 accountEditItems=data.items||[];
 accountEditItems.forEach(a=>{
  const o=document.createElement('option');
  o.value=a.id;o.textContent=a.number+' — '+a.bank_name;
  select.appendChild(o);
 });
 choice.style.display='block';
}
function loadAccountForEdit(){
 const id=document.getElementById('accountEditSelect').value;
 const form=document.getElementById('accountEditForm');
 if(!id){form.style.display='none';return}
 const a=accountEditItems.find(x=>String(x.id)===id);
 if(!a)return;
 document.getElementById('accountEditNumber').value=a.number;
 const bankSel=document.getElementById('accountEditBank');
 bankSel.innerHTML=banksCache.map(b=>`<option value="${b.id}">${b.name}</option>`).join('');
 bankSel.value=a.bank_id;
 form.style.display='block';
}
async function saveAccountChanges(){
 const id=document.getElementById('accountEditSelect').value;
 if(!id)return;
 const body={number:document.getElementById('accountEditNumber').value.trim(),bank_id:parseInt(document.getElementById('accountEditBank').value,10)};
 const res=await apiFetch('/api/accounts/'+id,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка запроса.'}));
  showNotice(data.error||'Ошибка запроса.',true);
  return;
 }
 showNotice('Изменения сохранены');
 await loadAccountsForEdit();
 document.getElementById('accountEditSelect').value=id;
 loadAccountForEdit();
}

async function loadAccountsForDelete(){
 const ownerId=document.getElementById('accountDeleteOwner').value;
 const choice=document.getElementById('accountDeleteChoice');
 const confirmBox=document.getElementById('accountDeleteConfirm');
 const select=document.getElementById('accountDeleteSelect');
 select.innerHTML='<option value="">Выберите счёт</option>';
 confirmBox.style.display='none';
 if(!ownerId){choice.style.display='none';return}
 const res=await apiFetch('/api/accounts?owner_id='+ownerId+'&page_size=1000');
 const data=await res.json();
 accountDeleteItems=data.items||[];
 accountDeleteItems.forEach(a=>{
  const o=document.createElement('option');
  o.value=a.id;o.textContent=a.number+' — '+a.bank_name;
  select.appendChild(o);
 });
 choice.style.display='block';
}
function showDeleteAccountInfo(){
 const id=document.getElementById('accountDeleteSelect').value;
 const confirmBox=document.getElementById('accountDeleteConfirm');
 if(!id){confirmBox.style.display='none';return}
 const a=accountDeleteItems.find(x=>String(x.id)===id);
 if(!a)return;
 document.getElementById('accountDeleteInfo').textContent='Счёт: '+a.number+' · '+a.bank_name;
 confirmBox.style.display='block';
}
function openDeleteAccountConfirm(){
 const id=document.getElementById('accountDeleteSelect').value;
 if(!id)return;
 const a=accountDeleteItems.find(x=>String(x.id)===id);
 if(!a)return;
 document.getElementById('deleteAccountModalText').textContent='Вы действительно хотите удалить счёт «'+a.number+'»?';
 document.getElementById('deleteAccountModal').style.display='flex';
}
function closeDeleteAccountConfirm(){document.getElementById('deleteAccountModal').style.display='none'}
async function confirmDeleteAccount(){
 const id=document.getElementById('accountDeleteSelect').value;
 if(!id)return;
 const res=await apiFetch('/api/accounts/'+id,{method:'DELETE'});
 closeDeleteAccountConfirm();
 if(!res.ok){
  const data=await res.json().catch(()=>({error:'Ошибка удаления.'}));
  showNotice(data.error||'Ошибка удаления.',true);
  return;
 }
 showNotice('Счёт удалён');
 document.getElementById('accountDeleteSelect').value='';
 await loadAccountsForDelete();
}

let importQueue=[];
let importActive=false;
let importCurrentSessionId=null;

function setupAccountImportDropZone(){
 const zone=document.getElementById('accountDropZone');
 const input=document.getElementById('accountFileInput');
 if(!zone||!input)return;

 function enqueue(fileList){
  const files=[...fileList].filter(Boolean);
  if(!files.length)return;
  importQueue.push(...files);
  document.getElementById('accountFileName').textContent=
   importQueue.length===1?importQueue[importQueue.length-1].name:(importQueue.length+' файл(ов) в очереди');
  processImportQueue();
 }

 input.addEventListener('change',()=>{enqueue(input.files);input.value=''});
 ['dragenter','dragover'].forEach(t=>zone.addEventListener(t,e=>{e.preventDefault();e.stopPropagation();zone.classList.add('dragover')}));
 ['dragleave','drop'].forEach(t=>zone.addEventListener(t,e=>{e.preventDefault();e.stopPropagation();zone.classList.remove('dragover')}));
 zone.addEventListener('drop',e=>enqueue(e.dataTransfer.files));
}
document.addEventListener('DOMContentLoaded',setupAccountImportDropZone);

async function processImportQueue(){
 if(importActive||!importQueue.length)return;
 importActive=true;
 const file=importQueue.shift();
 document.getElementById('accountImportStatus').textContent='Обрабатывается: '+file.name+'…';

 const form=new FormData();
 form.append('file',file,file.name);
 try{
  const res=await apiFetch('/api/accounts/import',{method:'POST',body:form});
  const data=await res.json().catch(()=>null);
  if(!res.ok){
   logImportReport({filename:file.name,error:(data&&data.error)||'Ошибка импорта.'});
   importActive=false;
   afterImportStep();
   return;
  }
  await handleImportOutcome(data);
 }catch(e){
  logImportReport({filename:file.name,error:'Сетевая ошибка при импорте.'});
  importActive=false;
  afterImportStep();
 }
}

function afterImportStep(){
 document.getElementById('accountImportStatus').textContent=
  importQueue.length?'Ожидание следующего файла в очереди…':'Импорт завершён.';
 if(document.getElementById('accounts-view').classList.contains('active'))loadAccountsView();
 processImportQueue();
}

async function handleImportOutcome(data){
 if(data&&data.session_id){
  importCurrentSessionId=data.session_id;
  if(data.dialog==='1a'||data.dialog==='1b'||data.dialog==='1c'){showImportInfoDialog(data.message);return}
  if(data.dialog==='2'){await showImportOwnerDialog(data);return}
  if(data.dialog==='3'){showImportBankDialog(data);return}
 }
 logImportReport(data);
 importActive=false;
 afterImportStep();
}

function logImportReport(report){
 const log=document.getElementById('importReportsLog');
 if(!log||!report)return;
 const row=document.createElement('div');
 row.className='log';
 const status=report.cancelled_at_row!=null?('Остановлен на строке '+report.cancelled_at_row):(report.error?'Ошибка':'Успешно');
 const details=report.error?report.error:('Создано: '+(report.created_accounts||0)+', пропущено (уже есть): '+(report.skipped_existing||0));
 row.innerHTML='<span class="muted">'+(report.filename||'')+'</span><b>'+status+'</b><span>'+details+'</span>';
 log.prepend(row);
}

async function sendImportResolve(decision){
 const sessionId=importCurrentSessionId;
 const res=await apiFetch('/api/accounts/import/'+sessionId+'/resolve',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(decision)});
 if(res.status===404){
  const data=await res.json().catch(()=>({error:'Сессия импорта не найдена или устарела, загрузите файл заново'}));
  showNotice(data.error||'Сессия импорта устарела.',true);
  importQueue=[];
  importCurrentSessionId=null;
  importActive=false;
  document.getElementById('accountFileInput').value='';
  document.getElementById('accountFileName').textContent='Файл не выбран';
  document.getElementById('accountImportStatus').textContent='Сессия импорта устарела. Загрузите файл заново.';
  return;
 }
 const data=await res.json().catch(()=>null);
 importCurrentSessionId=null;
 if(!res.ok){
  showNotice((data&&data.error)||'Ошибка импорта.',true);
  importActive=false;
  afterImportStep();
  return;
 }
 await handleImportOutcome(data);
}

// --- Диалог 1 (1a/1b/1c) - информационная остановка ---
function showImportInfoDialog(message){
 document.getElementById('importInfoMessage').textContent=message;
 document.getElementById('importInfoModal').style.display='flex';
}
async function importInfoAck(){
 document.getElementById('importInfoModal').style.display='none';
 await sendImportResolve({});
}

// --- Диалог 2 - новый владелец ---
async function showImportOwnerDialog(pause){
 await loadGroups(); // всегда свежий список - в этой же сессии импорта могла быть создана новая группа
 const isIndividual=!!pause.owner_full_name;
 document.getElementById('importOwnerPrompt').textContent=
  'Владелец «'+(pause.owner_full_name||pause.owner_company||'')+'» не найден в базе. Создать?';
 document.getElementById('importOwnerIndividualFields').style.display=isIndividual?'block':'none';
 document.getElementById('importOwnerCompanyField').style.display=isIndividual?'none':'block';
 if(isIndividual){
  const parts=pause.owner_full_name.trim().split(/\s+/).filter(Boolean);
  document.getElementById('importOwnerLastName').value=parts[0]||'';
  document.getElementById('importOwnerFirstName').value=parts[1]||'';
  document.getElementById('importOwnerMiddleName').value=parts[2]||'';
  document.getElementById('importOwnerCompanyName').value='';
 }else{
  document.getElementById('importOwnerCompanyName').value=pause.owner_company||'';
  document.getElementById('importOwnerLastName').value='';
  document.getElementById('importOwnerFirstName').value='';
  document.getElementById('importOwnerMiddleName').value='';
 }
 const groupSel=document.getElementById('importOwnerGroup');
 groupSel.innerHTML='<option value="">Выберите группу</option>'+
  groupsCache.map(g=>`<option value="${g.id}">${g.name}</option>`).join('')+
  '<option value="__new__">+ Создать новую группу</option>';
 groupSel.value='';
 document.getElementById('importOwnerNewGroupField').style.display='none';
 document.getElementById('importOwnerNewGroupName').value='';
 document.getElementById('importOwnerError').style.display='none';
 document.getElementById('importOwnerModal').style.display='flex';
}
function onImportOwnerGroupChange(){
 const v=document.getElementById('importOwnerGroup').value;
 document.getElementById('importOwnerNewGroupField').style.display=v==='__new__'?'block':'none';
}
async function importOwnerCancel(){
 document.getElementById('importOwnerModal').style.display='none';
 await sendImportResolve({cancel:true});
}
async function importOwnerCreate(){
 const err=document.getElementById('importOwnerError');
 err.style.display='none';
 const groupVal=document.getElementById('importOwnerGroup').value;
 if(!groupVal){err.textContent='Выберите группу или создайте новую.';err.style.display='block';return}
 const decision={
  first_name:document.getElementById('importOwnerFirstName').value.trim(),
  last_name:document.getElementById('importOwnerLastName').value.trim(),
  middle_name:document.getElementById('importOwnerMiddleName').value.trim(),
  company_name:document.getElementById('importOwnerCompanyName').value.trim(),
 };
 if(groupVal==='__new__'){
  const name=document.getElementById('importOwnerNewGroupName').value.trim();
  if(!name){err.textContent='Введите название новой группы.';err.style.display='block';return}
  decision.new_client_group_name=name;
 }else{
  decision.client_group_id=parseInt(groupVal,10);
 }
 document.getElementById('importOwnerModal').style.display='none';
 await sendImportResolve(decision);
}

// --- Диалог 3 - новый банк ---
function showImportBankDialog(pause){
 document.getElementById('importBankName').value=pause.bank_name||'';
 document.getElementById('importBankBik').value='';
 document.getElementById('importBankError').style.display='none';
 document.getElementById('importBankModal').style.display='flex';
}
async function importBankCancel(){
 document.getElementById('importBankModal').style.display='none';
 await sendImportResolve({cancel:true});
}
async function importBankCreate(){
 const err=document.getElementById('importBankError');
 err.style.display='none';
 const name=document.getElementById('importBankName').value.trim();
 if(!name){err.textContent='Введите название банка.';err.style.display='block';return}
 const bik=document.getElementById('importBankBik').value.trim();
 document.getElementById('importBankModal').style.display='none';
 await sendImportResolve({bank_name:name,bik:bik||null});
}
