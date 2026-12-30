import { FormEvent, ReactNode, useEffect, useRef, useState } from 'react';
import { ApiError, deleteUser, listUsers, Query, roles, saveUser, Stats, statuses, stats, User, UserInput, UserPage } from '@/services/UserService';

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

function initials(name:string) { return name.trim().split(/\s+/).slice(0,2).map(n=>n[0]?.toUpperCase()).join('') || '?'; }
function readableDate(value:string) { return value ? value.slice(0,10) : '—'; }
function message(error:unknown) { return error instanceof ApiError ? error.message : 'The directory is temporarily unavailable. Please retry.'; }

function Metric({title,value,icon,tone}:{title:string,value:number|undefined,icon:IconName,tone:string}) {
  return <div className="metric-card">
    <div className={'metric-icon '+tone}><Icon name={icon}/></div>
    <div><p>{title}</p><strong>{value ?? '–'}</strong></div>
  </div>;
}

type EditModal = {kind:'create'} | {kind:'edit'|'delete';user:User};
function UserDialog({modal,onClose,onSuccess}:{modal:EditModal,onClose:()=>void,onSuccess:(msg:string)=>void}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [busy,setBusy] = useState(false);
  const [failure,setFailure] = useState('');
  const [fields,setFields] = useState<Record<string,string>>({});
  const [form,setForm] = useState<UserInput>(() => modal.kind==='create' ? {...blank} : {
    username:modal.user.username,fullname:modal.user.fullname,email:modal.user.email,birthdate:modal.user.birthdate,role:modal.user.role,status:modal.user.status
  });
  useEffect(()=>{ const node=dialog.current; node?.showModal(); return ()=>{ if(node?.open)node.close(); }; },[]);
  const title = modal.kind==='create' ? 'Add a user' : modal.kind==='edit' ? 'Edit user' : 'Delete user?';
  const set = <K extends keyof UserInput>(key:K,value:UserInput[K]) => {
    setForm(old=>({...old,[key]:value})); setFields(old=>({...old,[key]:''}));
  };
  async function submit(event:FormEvent) {
    event.preventDefault();
    if (busy) return;
    setBusy(true); setFailure(''); setFields({});
    try {
      if(modal.kind==='delete') {
        await deleteUser(modal.user.id); onSuccess('User deleted.');
      } else {
        await saveUser(form, modal.kind==='edit' ? modal.user.id : undefined);
        onSuccess(modal.kind==='create'?'User added to the directory.':'User updated.');
      }
    } catch(error) {
      setFailure(message(error));
      if(error instanceof ApiError) setFields(error.fields);
    } finally { setBusy(false); }
  }
  const input = (key:'fullname'|'username'|'email'|'birthdate',label:string,type='text',placeholder='') =>
    <label className="field" htmlFor={key}>{label}{key==='birthdate'&&<small> (optional)</small>}
      <input id={key} type={type} value={form[key]} placeholder={placeholder} onChange={e=>set(key,e.target.value)}
        aria-invalid={!!fields[key]} aria-describedby={fields[key]?key+'-error':undefined} disabled={busy}
        required={key!=='birthdate'} maxLength={key==='fullname'?80:key==='username'?32:key==='email'?254:undefined}
        minLength={key==='username'?3:key==='fullname'?2:undefined} />
      {fields[key]&&<span className="field-error" id={key+'-error'}>{fields[key]}</span>}
    </label>;
  return <dialog className="modal" ref={dialog} aria-labelledby="dialog-title" onCancel={e=>{e.preventDefault();if(!busy)onClose();}}>
    <form onSubmit={submit}>
      <div className="dialog-head"><div><p className="eyebrow">DIRECTORY</p><h2 id="dialog-title">{title}</h2></div>
        <button type="button" aria-label="Close dialog" className="icon-button" disabled={busy} onClick={onClose}><Icon name="close"/></button>
      </div>
      {modal.kind==='delete' ? <p className="delete-message">Remove <strong>{modal.user.fullname}</strong> ({modal.user.email}) from this local directory? This cannot be undone.</p> :
        <div className="dialog-fields">
          {input('fullname','Full name','text','e.g. Alex Morgan')}
          {input('username','Username','text','e.g. alex.morgan')}
          {input('email','Email address','email','name@example.test')}
          {input('birthdate','Birth date','date')}
          <div className="field-grid">
            <label className="field" htmlFor="user-role">Role<select id="user-role" aria-label="Role" value={form.role} onChange={e=>set('role',e.target.value as UserInput['role'])} disabled={busy} aria-describedby={fields.role?'role-error':undefined}>
              {roles.map(role=><option key={role}>{role}</option>)}
            </select>{fields.role&&<span className="field-error" id="role-error">{fields.role}</span>}</label>
            <label className="field" htmlFor="user-status">Status<select id="user-status" aria-label="Status" value={form.status} onChange={e=>set('status',e.target.value as UserInput['status'])} disabled={busy} aria-describedby={fields.status?'status-error':undefined}>
              {statuses.map(status=><option key={status}>{status}</option>)}
            </select>{fields.status&&<span className="field-error" id="status-error">{fields.status}</span>}</label>
          </div>
          <p className="form-note">Roles are directory labels, not authentication permissions.</p>
        </div>}
      {failure&&<p className="notice error" role="alert">{failure}</p>}
      <footer className="dialog-footer">
        <button type="button" className="button secondary" onClick={onClose} disabled={busy}>Cancel</button>
        <button type="submit" className={'button '+(modal.kind==='delete'?'danger':'primary')} disabled={busy}>{busy?'Working…':modal.kind==='delete'?'Delete user':modal.kind==='create'?'Add user':'Save changes'}</button>
      </footer>
    </form>
  </dialog>;
}

export default function Home() {
  const [query,setQuery]=useState<Query>(initialQuery);
  const [search,setSearch]=useState('');
  const [result,setResult]=useState<UserPage|null>(null);
  const [metrics,setMetrics]=useState<Stats|null>(null);
  const [requestError,setRequestError]=useState('');
  const [settledKey,setSettledKey]=useState('');
  const [revision,setRevision]=useState(0);
  const requestKey=JSON.stringify([query,revision]);
  const loading=settledKey!==requestKey;
  const loadError=loading?'':requestError;
  const [modal,setModal]=useState<EditModal|null>(null);
  const [notice,setNotice]=useState('');
  useEffect(()=>{
    const t=setTimeout(()=>setQuery(old=>old.q===search.trim()?old:{...old,q:search.trim(),page:1}),240);
    return ()=>clearTimeout(t);
  },[search]);
  useEffect(()=>{
    const controller=new AbortController();
    Promise.all([listUsers(query,controller.signal),stats(controller.signal)])
      .then(([page,summary])=>{
        if(controller.signal.aborted)return;
        const maxPage=Math.max(1,Math.ceil(page.total/page.pageSize));
        if(query.page>maxPage) {setQuery(old=>({...old,page:maxPage}));return;}
        setResult(page);setMetrics(summary);setRequestError('');setSettledKey(requestKey);
      }).catch(error=>{
        if(controller.signal.aborted)return;
        setRequestError(message(error));setSettledKey(requestKey);
      });
    return ()=>controller.abort();
  },[query,requestKey]);
  const filter=(key:'role'|'status'|'sort',value:string)=>setQuery(old=>({...old,[key]:value,page:1}));
  const reset=()=>{setSearch('');setQuery(initialQuery);};
  const reload=()=>setRevision(old=>old+1);
  const total=result?.total??0;
  const pageCount=Math.max(1,Math.ceil(total/query.pageSize));
  const success=(msg:string)=>{setModal(null);setNotice(msg);reload();};
  const filtered=!!(query.q||query.role||query.status);
  const metricData = metrics??undefined;
  return <div className="workspace">
    <aside className="sidebar">
      <div className="brand"><span className="brand-mark"><Icon name="grid" size={21}/></span><span>Directory<span className="brand-dot">.</span><small>People management</small></span></div>
      <div className="nav-caption">WORKSPACE</div>
      <a href="#directory" className="nav-item active"><Icon name="users" size={18}/> User directory</a>
      <a href="#overview" className="nav-item"><Icon name="grid" size={18}/> Overview</a>
      <div className="sidebar-bottom">
        <span className="local-indicator"><span/> Local demo</span>
        <p>Next.js · Go · SQLite</p>
        <p>Use fictional records only.</p>
      </div>
    </aside>
    <main className="main">
      <header className="topbar"><div className="breadcrumb">Workspace <Icon name="chevron" size={14}/> <strong>Users</strong></div><span className="demo-tag"><span/> Portfolio demo</span></header>
      <div className="content">
        <section id="overview" aria-labelledby="overview-title" className="overview">
          <div className="page-heading"><div><p className="eyebrow">PEOPLE &amp; ACCESS</p><h1 id="overview-title">User directory</h1><p>Manage records, organize roles, and track account status in one place.</p></div>
            <button className="button primary" onClick={()=>{setNotice('');setModal({kind:'create'});}}><Icon name="plus" size={19}/> Add user</button>
          </div>
          <div className="metrics">
            <Metric title="Total users" value={metricData?.total} icon="users" tone="lavender"/>
            <Metric title="Active users" value={metricData?.active} icon="check" tone="green"/>
            <Metric title="Invited users" value={metricData?.invited} icon="clock" tone="amber"/>
            <Metric title="Inactive users" value={metricData?.inactive} icon="minus" tone="slate"/>
          </div>
          <div className="role-summary">
            <div><h2>Role distribution</h2><p>Directory records by assigned role</p></div>
            <div className="role-bar-wrap">
              <div className="role-bar" role="img" aria-label={metrics?'Roles: '+metrics.admin+' Admin, '+metrics.member+' Member, '+metrics.viewer+' Viewer':'Role data unavailable'}>
                {metrics && metrics.total>0 && [['Admin',metrics.admin],['Member',metrics.member],['Viewer',metrics.viewer]].map(([label,count],idx)=>
                  <span className={'role-segment segment-'+idx} key={label} style={{width:(Number(count)/metrics.total*100)+'%'}}/>)}
              </div>
              <div className="role-legend">{(['Admin','Member','Viewer'] as const).map((label,i)=>
                <span key={label}><i className={'segment-'+i}/>{label} <b>{metrics?.[label.toLowerCase() as 'admin'|'member'|'viewer']??'–'}</b></span>)}</div>
            </div>
          </div>
        </section>
        <section id="directory" className="directory-panel" aria-labelledby="directory-title">
          <div className="panel-head"><div><h2 id="directory-title">All users <span className="count-badge">{result?total:'–'}</span></h2><p>Search, filter and manage your directory.</p></div>
            <button className="icon-button" title="Refresh data" aria-label="Refresh data" onClick={reload} disabled={loading}><Icon name="refresh"/></button>
          </div>
          <div className="toolbar">
            <label className="search-box"><Icon name="search" size={18}/><span className="sr-only">Search users</span><input type="search" value={search} maxLength={120} onChange={e=>setSearch(e.target.value)} placeholder="Search name, email or username…"/></label>
            <label className="select-box"><span className="sr-only">Filter by role</span><select value={query.role} onChange={e=>filter('role',e.target.value)}><option value="">All roles</option>{roles.map(r=><option key={r}>{r}</option>)}</select></label>
            <label className="select-box"><span className="sr-only">Filter by status</span><select value={query.status} onChange={e=>filter('status',e.target.value)}><option value="">All statuses</option>{statuses.map(s=><option key={s}>{s}</option>)}</select></label>
            <label className="select-box"><span className="sr-only">Sort users</span><select value={query.sort} onChange={e=>filter('sort',e.target.value)}><option value="newest">Newest first</option><option value="oldest">Oldest first</option><option value="name">Name A–Z</option><option value="name-desc">Name Z–A</option></select></label>
            {filtered&&<button type="button" className="text-button" onClick={reset}>Clear filters</button>}
          </div>
          {notice&&<div className="notice success" role="status"><Icon name="check" size={18}/>{notice}<button className="icon-button" aria-label="Dismiss notification" onClick={()=>setNotice('')}><Icon name="close" size={16}/></button></div>}
          {loadError ? <div className="empty-state" role="alert"><span className="empty-icon"><Icon name="refresh" size={25}/></span><h3>Could not load users</h3><p>{loadError}</p><button className="button secondary" onClick={reload}>Retry</button></div> :
            loading ? <div className="empty-state" role="status"><div className="spinner" aria-hidden="true"/><h3>Loading the directory…</h3></div> :
            result?.items.length ? <div className="table-wrap"><table className="users-table">
              <thead><tr><th scope="col">Name / username</th><th scope="col">Email</th><th scope="col">Role</th><th scope="col">Status</th><th scope="col">Added</th><th scope="col"><span className="sr-only">Actions</span></th></tr></thead>
              <tbody>{result.items.map(user=><tr key={user.id}>
                <td><div className="person"><span className={'avatar color-'+(user.id%5)}>{initials(user.fullname)}</span><span><strong>{user.fullname}</strong><small>@{user.username}</small></span></div></td>
                <td className="email-cell">{user.email}</td>
                <td><span className={'role-pill '+user.role.toLowerCase()}>{user.role}</span></td>
                <td><span className={'status-pill '+user.status.toLowerCase()}><i/>{user.status}</span></td>
                <td className="date-cell">{readableDate(user.createdAt)}</td>
                <td><div className="row-actions"><button className="icon-button" aria-label={'Edit '+user.fullname} title="Edit user" onClick={()=>{setNotice('');setModal({kind:'edit',user});}}><Icon name="edit" size={17}/></button><button className="icon-button remove" aria-label={'Delete '+user.fullname} title="Delete user" onClick={()=>{setNotice('');setModal({kind:'delete',user});}}><Icon name="trash" size={17}/></button></div></td>
              </tr>)}</tbody>
            </table></div> :
            <div className="empty-state"><span className="empty-icon"><Icon name={filtered?'search':'users'} size={25}/></span><h3>{filtered?'No matching users':'Your directory is empty'}</h3><p>{filtered?'Try changing your search or filters.':'Add a fictional user to explore the workflow.'}</p><button className="button secondary" onClick={filtered?reset:()=>setModal({kind:'create'})}>{filtered?'Clear filters':'Add a user'}</button></div>}
          {!loadError&&!loading&&result&&total>0&&<div className="pagination"><p>Showing <strong>{(query.page-1)*query.pageSize+1}–{Math.min(query.page*query.pageSize,total)}</strong> of <strong>{total}</strong> users</p><div>
            <button className="button secondary small" aria-label="Previous page" disabled={query.page===1} onClick={()=>setQuery(old=>({...old,page:old.page-1}))}><Icon name="arrow-left" size={16}/> Previous</button>
            <span className="page-label">{query.page} / {pageCount}</span>
            <button className="button secondary small" aria-label="Next page" disabled={query.page>=pageCount} onClick={()=>setQuery(old=>({...old,page:old.page+1}))}>Next <Icon name="arrow-right" size={16}/></button>
          </div></div>}
        </section>
        <footer className="footer-note">Directory is a local portfolio project · Not a production identity or access-management system.</footer>
      </div>
    </main>
    {modal&&<UserDialog key={modal.kind==='create'?'create':modal.kind+modal.user.id} modal={modal} onClose={()=>setModal(null)} onSuccess={success}/>}
  </div>;
}
