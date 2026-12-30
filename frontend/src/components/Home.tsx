import { FormEvent, ReactNode, useEffect, useRef, useState } from 'react';
import { ApiError, deleteUser, isPublicDemo, listUsers, Query, resetDemo, roles, saveUser, Stats, statuses, stats, subscribeDemo, User, UserInput, UserPage } from '@/services/UserService';
import { copy, Copy, errorFields, errorMessage, Feedback, Locale, readableDate, setLanguage, validate } from '@/lib/i18n';

const initialQuery: Query = {q:'', role:'', status:'', sort:'newest', page:1, pageSize:6};
const blank: UserInput = {username:'', fullname:'', email:'', birthdate:'', role:'Member', status:'Active'};
type IconName = 'grid' | 'users' | 'check' | 'clock' | 'minus' | 'plus' | 'search' | 'arrow-left' | 'arrow-right' | 'edit' | 'trash' | 'refresh' | 'close' | 'chevron';

function Icon({name,size=20}:{name:IconName,size?:number}) {
  const paths: Record<IconName, ReactNode> = {
    grid:<><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></>,
    users:<><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></>,
    check:<><circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/></>,
    clock:<><circle cx="12" cy="12" r="9"/><path d="M12 7v5l4 2"/></>,
    minus:<><circle cx="12" cy="12" r="9"/><path d="M8 12h8"/></>,
    plus:<path d="M12 5v14M5 12h14"/>,
    search:<><circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 4.5 4.5"/></>,
    'arrow-left':<path d="m13 6-6 6 6 6M7 12h13"/>,
    'arrow-right':<path d="m11 6 6 6-6 6M17 12H4"/>,
    edit:<><path d="m14 5 5 5M4 20l4-.7L20 7a2 2 0 0 0-3-3L5 16Z"/></>,
    trash:<><path d="M4 7h16M9 7V4h6v3M7 7l1 13h8l1-13M10 10v7M14 10v7"/></>,
    refresh:<><path d="M20 11a8 8 0 1 0-2 6M20 4v7h-7"/></>,
    close:<path d="m6 6 12 12M18 6 6 18"/>,
    chevron:<path d="m9 18 6-6-6-6"/>,
  };
  return <svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">{paths[name]}</svg>;
}

function initials(name:string,locale:Locale) { return name.trim().split(/\s+/).slice(0,2).map(n=>Array.from(n)[0]?.toLocaleUpperCase(locale)).join('') || '?'; }

function Metric({title,value,icon,tone,selected,onSelect}:{title:string,value:number|undefined,icon:IconName,tone:string,selected:boolean,onSelect:()=>void}) {
  return <button type="button" className={'metric-card interactive'+(selected?' selected':'')} aria-pressed={selected} onClick={onSelect}>
    <div className={'metric-icon '+tone}><Icon name={icon}/></div>
    <div><p>{title}</p><strong>{value ?? '–'}</strong></div>
    <span className="metric-chevron"><Icon name="chevron" size={16}/></span>
  </button>;
}

type EditModal = {kind:'create'} | {kind:'edit'|'delete';user:User};
function UserDialog({modal,onClose,onSuccess,t,locale}:{modal:EditModal,onClose:()=>void,onSuccess:(msg:Feedback)=>void,t:Copy,locale:Locale}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [busy,setBusy] = useState(false);
  const [failure,setFailure] = useState<unknown>(null);
  const [fields,setFields] = useState<(keyof UserInput)[]>([]);
  const [form,setForm] = useState<UserInput>(() => modal.kind==='create' ? {...blank} : {
    username:modal.user.username,fullname:modal.user.fullname,email:modal.user.email,birthdate:modal.user.birthdate,role:modal.user.role,status:modal.user.status
  });
  useEffect(()=>{ const node=dialog.current; node?.showModal(); return ()=>{ if(node?.open)node.close(); }; },[]);
  const title = modal.kind==='create' ? t.addTitle : modal.kind==='edit' ? t.editUser : t.deleteTitle;
  const set = <K extends keyof UserInput>(key:K,value:UserInput[K]) => {
    setForm(old=>({...old,[key]:value})); setFields(old=>old.filter(field=>field!==key));
  };
  async function submit(event:FormEvent) {
    event.preventDefault();
    if (busy) return;
    setFailure(null);setFields([]);
    if(modal.kind!=='delete') {
      const errors=validate(form);
      if(errors.length) {
        setFields(errors);setFailure(new ApiError('validation',422,errors));return;
      }
    }
    setBusy(true);
    try {
      if(modal.kind==='delete') {
        await deleteUser(modal.user.id); onSuccess('deleteSuccess');
      } else {
        await saveUser(form, modal.kind==='edit' ? modal.user.id : undefined);
        onSuccess(modal.kind==='create'?'addSuccess':'updateSuccess');
      }
    } catch(error) {
      setFailure(error);setFields(errorFields(error));
    } finally { setBusy(false); }
  }
  const input = (key:'fullname'|'username'|'email'|'birthdate',label:string,type='text',placeholder='') =>
    <div className="field"><label htmlFor={key}>{label}{key==='birthdate'&&<small> ({t.optional})</small>}</label>
      <input id={key} type={type} value={form[key]} placeholder={placeholder} onChange={e=>set(key,e.target.value)}
        aria-invalid={fields.includes(key)} aria-describedby={fields.includes(key)?key+'-error':undefined} disabled={busy}
        required={key!=='birthdate'} maxLength={key==='fullname'?80:key==='username'?32:key==='email'?254:undefined}
        minLength={key==='username'?3:key==='fullname'?2:undefined} lang={locale} />
      {fields.includes(key)&&<span className="field-error" id={key+'-error'}>{t.fieldErrors[key]}</span>}
    </div>;
  return <dialog className="modal" ref={dialog} aria-labelledby="dialog-title" onCancel={e=>{e.preventDefault();if(!busy)onClose();}} lang={locale}>
    <form onSubmit={submit} noValidate>
      <div className="dialog-head"><div><p className="eyebrow">{t.brand}</p><h2 id="dialog-title">{title}</h2></div>
        <button type="button" aria-label={t.close} className="icon-button" disabled={busy} onClick={onClose}><Icon name="close"/></button>
      </div>
      {modal.kind==='delete' ? <p className="delete-message">{t.removeBefore}{t.removeBefore?' ':''}<strong>{modal.user.fullname}</strong> ({modal.user.email}) {t.removeAfter}</p> :
        <div className="dialog-fields">
          {input('fullname',t.fullName,'text',t.fullNamePlaceholder)}
          {input('username',t.username,'text',t.usernamePlaceholder)}
          {input('email',t.emailAddress,'email','name@example.test')}
          {input('birthdate',t.birthDate,'date')}
          <div className="field-grid">
            <div className="field"><label htmlFor="user-role">{t.role}</label><select id="user-role" value={form.role} onChange={e=>set('role',e.target.value as UserInput['role'])} disabled={busy} aria-invalid={fields.includes('role')} aria-describedby={fields.includes('role')?'role-error':undefined}>
              {roles.map(role=><option key={role} value={role}>{t.roleNames[role]}</option>)}
            </select>{fields.includes('role')&&<span className="field-error" id="role-error">{t.fieldErrors.role}</span>}</div>
            <div className="field"><label htmlFor="user-status">{t.status}</label><select id="user-status" value={form.status} onChange={e=>set('status',e.target.value as UserInput['status'])} disabled={busy} aria-invalid={fields.includes('status')} aria-describedby={fields.includes('status')?'status-error':undefined}>
              {statuses.map(status=><option key={status} value={status}>{t.statusNames[status]}</option>)}
            </select>{fields.includes('status')&&<span className="field-error" id="status-error">{t.fieldErrors.status}</span>}</div>
          </div>
          <p className="form-note">{t.roleDisclaimer}</p>
          {isPublicDemo&&<p className="form-note demo-warning">{t.demoFormNote}</p>}
        </div>}
      {failure!==null&&<p className="notice error" role="alert">{errorMessage(failure,t)}</p>}
      <footer className="dialog-footer">
        <button type="button" className="button secondary" onClick={onClose} disabled={busy}>{t.cancel}</button>
        <button type="submit" className={'button '+(modal.kind==='delete'?'danger':'primary')} disabled={busy}>{busy?t.working:modal.kind==='delete'?t.deleteUser:modal.kind==='create'?t.add:t.save}</button>
      </footer>
    </form>
  </dialog>;
}

function ResetDialog({t,locale,onClose,onSuccess}:{t:Copy,locale:Locale,onClose:()=>void,onSuccess:()=>void}) {
  const dialog=useRef<HTMLDialogElement>(null);
  const [busy,setBusy]=useState(false);
  const [failure,setFailure]=useState<unknown>(null);
  useEffect(()=>{const node=dialog.current;node?.showModal();return ()=>{if(node?.open)node.close();}},[]);
  async function submit(event:FormEvent){
    event.preventDefault();
    if(busy)return;
    setBusy(true);setFailure(null);
    try{await resetDemo();onSuccess();}catch(error){setFailure(error);}finally{setBusy(false);}
  }
  return <dialog className="modal" lang={locale} aria-labelledby="reset-title" ref={dialog} onCancel={event=>{event.preventDefault();if(!busy)onClose();}}>
    <form onSubmit={submit}>
      <div className="dialog-head"><div><p className="eyebrow">{t.publicDemo}</p><h2 id="reset-title">{t.resetTitle}</h2></div><button type="button" className="icon-button" aria-label={t.close} onClick={onClose} disabled={busy}><Icon name="close"/></button></div>
      <p className="delete-message">{t.resetDescription}</p>
      {failure!==null&&<p className="notice error" role="alert">{errorMessage(failure,t)}</p>}
      <footer className="dialog-footer"><button type="button" className="button secondary" onClick={onClose} disabled={busy}>{t.cancel}</button><button type="submit" className="button primary" disabled={busy}>{busy?t.working:t.resetDemo}</button></footer>
    </form>
  </dialog>;
}

function RolePill({user,t}:{user:User,t:Copy}) { return <span className={'role-pill '+user.role.toLowerCase()}>{t.roleNames[user.role]}</span>; }
function StatusPill({user,t}:{user:User,t:Copy}) { return <span className={'status-pill '+user.status.toLowerCase()}><i/>{t.statusNames[user.status]}</span>; }
function Person({user,locale}:{user:User,locale:Locale}) { return <div className="person"><span aria-hidden="true" className={'avatar color-'+(user.id%5)}>{initials(user.fullname,locale)}</span><span><strong>{user.fullname}</strong><small>@{user.username}</small></span></div>; }
function RowActions({user,t,locale,onEdit,onDelete,mobile=false}:{user:User,t:Copy,locale:Locale,onEdit:()=>void,onDelete:()=>void,mobile?:boolean}) {
  const editLabel=locale==='tr'?user.fullname+' adlı kullanıcıyı düzenle':'Edit '+user.fullname;
  const deleteLabel=locale==='tr'?user.fullname+' adlı kullanıcıyı sil':'Delete '+user.fullname;
  return <div className={mobile?'card-actions':'row-actions'}>
    <button type="button" className={mobile?'button secondary small':'icon-button'} aria-label={editLabel} title={t.editUser} onClick={onEdit}><Icon name="edit" size={17}/>{mobile&&t.edit}</button>
    <button type="button" className={mobile?'button secondary small remove':'icon-button remove'} aria-label={deleteLabel} title={t.deleteUser} onClick={onDelete}><Icon name="trash" size={17}/>{mobile&&t.delete}</button>
  </div>;
}

export default function Home({locale}:{locale:Locale}) {
  const t=copy(locale);
  const [query,setQuery]=useState<Query>(initialQuery);
  const [search,setSearch]=useState('');
  const [result,setResult]=useState<UserPage|null>(null);
  const [metrics,setMetrics]=useState<Stats|null>(null);
  const [requestError,setRequestError]=useState<unknown>(null);
  const [settledKey,setSettledKey]=useState('');
  const [revision,setRevision]=useState(0);
  const requestKey=JSON.stringify([query,revision]);
  const loading=settledKey!==requestKey;
  const loadError=loading?null:requestError;
  const [modal,setModal]=useState<EditModal|null>(null);
  const [notice,setNotice]=useState<Feedback|null>(null);
  const [resetOpen,setResetOpen]=useState(false);
  useEffect(()=>subscribeDemo(()=>setRevision(old=>old+1)),[]);
  useEffect(()=>{
    const timer=setTimeout(()=>setQuery(old=>old.q===search.trim()?old:{...old,q:search.trim(),page:1}),240);
    return ()=>clearTimeout(timer);
  },[search]);
  useEffect(()=>{
    const controller=new AbortController();
    Promise.all([listUsers(query,controller.signal),stats(controller.signal)])
      .then(([page,summary])=>{
        if(controller.signal.aborted)return;
        const maxPage=Math.max(1,Math.ceil(page.total/page.pageSize));
        if(query.page>maxPage) {setQuery(old=>({...old,page:maxPage}));return;}
        setResult(page);setMetrics(summary);setRequestError(null);setSettledKey(requestKey);
      }).catch(error=>{
        if(controller.signal.aborted)return;
        setRequestError(error);setSettledKey(requestKey);
      });
    return ()=>controller.abort();
  },[query,requestKey]);
  const filter=(key:'role'|'status'|'sort',value:string)=>setQuery(old=>({...old,[key]:value,page:1}));
  const reset=()=>{setSearch('');setQuery(old=>({...old,q:'',role:'',status:'',page:1}));};
  const reload=()=>setRevision(old=>old+1);
  const total=result?.total??0;
  const pageCount=Math.max(1,Math.ceil(total/query.pageSize));
  const success=(msg:Feedback)=>{setModal(null);setNotice(msg);reload();};
  const filtered=!!(query.q||query.role||query.status);
  const metricData=loadError?undefined:metrics??undefined;
  const openModal=(next:EditModal)=>{setNotice(null);setModal(next);};
  const activePercent=metricData&&metricData.total>0?new Intl.NumberFormat(locale,{style:'percent',maximumFractionDigits:0}).format(metricData.active/metricData.total):'–';
  const range=result?((query.page-1)*query.pageSize+1)+'–'+Math.min(query.page*query.pageSize,total):'';
  return <div className="workspace" lang={locale}>
    <aside className="sidebar">
      <div className="brand"><span className="brand-mark"><Icon name="grid" size={21}/></span><span>{t.brand}<span className="brand-dot">.</span><small>{t.brandSubtitle}</small></span></div>
      <div className="nav-caption">{t.workspace}</div>
      <a href="#directory" className="nav-item active"><Icon name="users" size={18}/> {t.nav}</a>
      <a href="#overview" className="nav-item"><Icon name="grid" size={18}/> {t.overview}</a>
      <div className="sidebar-bottom">
        <span className="local-indicator"><span/> {isPublicDemo?t.publicDemo:t.localDemo}</span>
        <p>{isPublicDemo?"Next.js · localStorage":"Next.js · Go · SQLite"}</p>
        <p>{t.fictional}</p>
      </div>
    </aside>
    <main className="main">
      <header className="topbar"><div className="breadcrumb">{t.workspace} <Icon name="chevron" size={14}/> <strong>{t.users}</strong></div><div className="topbar-actions"><span className="demo-tag"><span/> {isPublicDemo?t.publicDemo:t.portfolio}</span>
        <div className="language-switch" role="group" aria-label={t.language}>
          <button type="button" lang="en" aria-label="English" aria-pressed={locale==='en'} onClick={()=>setLanguage('en')}>EN</button>
          <button type="button" lang="tr" aria-label="Türkçe" aria-pressed={locale==='tr'} onClick={()=>setLanguage('tr')}>TR</button>
        </div>
      </div></header>
      <div className="content">
        {isPublicDemo&&<div className="demo-banner"><span className="demo-banner-icon"><Icon name="grid" size={19}/></span><div><h2>{t.demoBannerTitle}</h2><p>{t.demoBannerText}</p></div><button type="button" className="button secondary small" onClick={()=>setResetOpen(true)}><Icon name="refresh" size={15}/>{t.resetDemo}</button></div>}
        <section id="overview" aria-labelledby="overview-title" className="overview">
          <div className="page-heading"><div><p className="eyebrow">{t.headingEyebrow}</p><h1 id="overview-title">{t.heading}</h1><p>{t.tagline}</p></div>
            <button className="button primary" onClick={()=>openModal({kind:'create'})}><Icon name="plus" size={19}/> {t.add}</button>
          </div>
          <div className="metrics">
            <Metric title={t.total} value={metricData?.total} icon="users" tone="lavender" selected={query.status===''} onSelect={()=>filter('status','')}/>
            <Metric title={t.active} value={metricData?.active} icon="check" tone="green" selected={query.status==='Active'} onSelect={()=>filter('status',query.status==='Active'?'':'Active')}/>
            <Metric title={t.invited} value={metricData?.invited} icon="clock" tone="amber" selected={query.status==='Invited'} onSelect={()=>filter('status',query.status==='Invited'?'':'Invited')}/>
            <Metric title={t.inactive} value={metricData?.inactive} icon="minus" tone="slate" selected={query.status==='Inactive'} onSelect={()=>filter('status',query.status==='Inactive'?'':'Inactive')}/>
          </div>
          <p className="metric-help">{t.quickFilter}</p>
          <div className="role-summary">
            <div><h2>{t.roleDistribution}</h2><p>{t.roleHint}</p><span className="active-summary"><i/>{activePercent} {t.percentActive}</span></div>
            <div className="role-bar-wrap">
              <div className="role-bar" role="img" aria-label={metricData?roles.map(role=>t.roleNames[role]+' '+metricData[role.toLowerCase() as 'admin'|'member'|'viewer']).join(', '):t.roleUnavailable}>
                {metricData && metricData.total>0 && roles.map((role,idx)=>
                  <span className={'role-segment segment-'+idx} key={role} style={{width:(metricData[role.toLowerCase() as 'admin'|'member'|'viewer']/metricData.total*100)+'%'}}/>)}
              </div>
              <div className="role-legend">{roles.map((role,i)=>
                <button type="button" key={role} aria-pressed={query.role===role} onClick={()=>filter('role',query.role===role?'':role)}><i className={'segment-'+i}/>{t.roleNames[role]} <b>{metricData?.[role.toLowerCase() as 'admin'|'member'|'viewer']??'–'}</b></button>)}</div>
            </div>
          </div>
        </section>
        <section id="directory" className="directory-panel" aria-labelledby="directory-title">
          <div className="panel-head"><div><h2 id="directory-title">{filtered?t.filteredUsers:t.allUsers} <span className="count-badge">{result&&!loading&&!loadError?total:'–'}</span></h2><p>{t.directoryHint}</p></div>
            <button type="button" className="icon-button" title={t.refresh} aria-label={t.refresh} onClick={reload} disabled={loading}><Icon name="refresh"/></button>
          </div>
          <div className="toolbar">
            <label className="search-box"><Icon name="search" size={18}/><span className="sr-only">{t.search}</span><input type="search" value={search} maxLength={120} onChange={e=>setSearch(e.target.value)} placeholder={t.searchPlaceholder}/></label>
            <div className="select-box"><label className="sr-only" htmlFor="filter-role">{t.filterRole}</label><select id="filter-role" value={query.role} onChange={e=>filter('role',e.target.value)}><option value="">{t.allRoles}</option>{roles.map(r=><option key={r} value={r}>{t.roleNames[r]}</option>)}</select></div>
            <div className="select-box"><label className="sr-only" htmlFor="filter-status">{t.filterStatus}</label><select id="filter-status" value={query.status} onChange={e=>filter('status',e.target.value)}><option value="">{t.allStatuses}</option>{statuses.map(s=><option key={s} value={s}>{t.statusNames[s]}</option>)}</select></div>
            <div className="select-box"><label className="sr-only" htmlFor="sort-users">{t.sort}</label><select id="sort-users" value={query.sort} onChange={e=>filter('sort',e.target.value)}><option value="newest">{t.newest}</option><option value="oldest">{t.oldest}</option><option value="name">{t.nameAZ}</option><option value="name-desc">{t.nameZA}</option></select></div>
            {filtered&&<button type="button" className="text-button" onClick={reset}>{t.clear}</button>}
          </div>
          {notice&&<div className="notice success" role="status"><Icon name="check" size={18}/>{t[notice]}<button type="button" className="icon-button" aria-label={t.dismiss} onClick={()=>setNotice(null)}><Icon name="close" size={16}/></button></div>}
          {loadError!==null ? <div className="empty-state" role="alert"><span className="empty-icon"><Icon name="refresh" size={25}/></span><h3>{t.loadFailed}</h3><p>{errorMessage(loadError,t)}</p><button className="button secondary" onClick={reload}>{t.retry}</button></div> :
            loading ? <div className="empty-state" role="status"><div className="spinner" aria-hidden="true"/><h3>{t.loading}</h3></div> :
            result?.items.length ? <>
              <div className="table-wrap desktop-records"><table className="users-table">
                <thead><tr><th scope="col">{t.nameUsername}</th><th scope="col">{t.email}</th><th scope="col">{t.role}</th><th scope="col">{t.status}</th><th scope="col">{t.added}</th><th scope="col"><span className="sr-only">{t.actions}</span></th></tr></thead>
                <tbody>{result.items.map(user=><tr key={user.id}>
                  <td><Person user={user} locale={locale}/></td>
                  <td className="email-cell">{user.email}</td><td><RolePill user={user} t={t}/></td><td><StatusPill user={user} t={t}/></td><td className="date-cell">{readableDate(user.createdAt,locale)}</td>
                  <td><RowActions user={user} t={t} locale={locale} onEdit={()=>openModal({kind:'edit',user})} onDelete={()=>openModal({kind:'delete',user})}/></td>
                </tr>)}</tbody></table>
              </div>
              <ul className="mobile-records" aria-label={t.users}>
                {result.items.map(user=><li className="user-card" key={user.id}>
                  <div className="card-head"><Person user={user} locale={locale}/><StatusPill user={user} t={t}/></div>
                  <dl className="card-details">
                    <div><dt>{t.email}</dt><dd>{user.email}</dd></div><div><dt>{t.role}</dt><dd><RolePill user={user} t={t}/></dd></div>
                    <div><dt>{t.added}</dt><dd>{readableDate(user.createdAt,locale)}</dd></div>
                  </dl>
                  <RowActions user={user} t={t} locale={locale} onEdit={()=>openModal({kind:'edit',user})} onDelete={()=>openModal({kind:'delete',user})} mobile/>
                </li>)}
              </ul>
            </> :
            <div className="empty-state"><span className="empty-icon"><Icon name={filtered?'search':'users'} size={25}/></span><h3>{filtered?t.noMatches:t.empty}</h3><p>{filtered?t.noMatchesHint:t.emptyHint}</p><button className="button secondary" onClick={filtered?reset:()=>openModal({kind:'create'})}>{filtered?t.clear:t.addTitle}</button></div>}
          {!loadError&&!loading&&result&&total>0&&<div className="pagination">
            <div className="pagination-summary"><p>{t.showing} <strong>{range}</strong> {t.of} <strong>{total}</strong> {t.userCount}</p>
              <label className="page-size"><span>{t.pageSize}</span><select aria-label={t.pageSize} value={query.pageSize} onChange={e=>setQuery(old=>({...old,pageSize:Number(e.target.value),page:1}))}>{[6,12,24].map(n=><option value={n} key={n}>{n}</option>)}</select></label>
            </div>
            <div className="page-controls">
              <button className="button secondary small" aria-label={t.previousPage} disabled={query.page===1} onClick={()=>setQuery(old=>({...old,page:old.page-1}))}><Icon name="arrow-left" size={16}/> {t.previous}</button>
              <span className="page-label">{query.page} / {pageCount}</span>
              <button className="button secondary small" aria-label={t.nextPage} disabled={query.page>=pageCount} onClick={()=>setQuery(old=>({...old,page:old.page+1}))}>{t.next} <Icon name="arrow-right" size={16}/></button>
            </div>
          </div>}
        </section>
        <footer className="footer-note">{isPublicDemo?t.demoFooter:t.footer}</footer>
      </div>
    </main>
    {isPublicDemo&&resetOpen&&<ResetDialog t={t} locale={locale} onClose={()=>setResetOpen(false)} onSuccess={()=>{setResetOpen(false);setNotice('resetSuccess');setSearch('');setQuery(initialQuery);reload();}}/>}
    {modal&&<UserDialog key={modal.kind==='create'?'create':modal.kind+modal.user.id} modal={modal} onClose={()=>setModal(null)} onSuccess={success} t={t} locale={locale}/>}
  </div>;
}
