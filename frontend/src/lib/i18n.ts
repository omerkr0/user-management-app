import { useSyncExternalStore } from 'react';
import { ApiError, UserInput } from '@/services/UserService';

export type Locale = 'en' | 'tr';
const en = {
  title:'Directory · User management', publicTitle:'Directory · Public browser demo', publicDescription:'Interactive fictional user directory stored only in this browser. No account, backend, or shared data.', description:'Local user management dashboard built with Next.js, Go and SQLite.',
  brand:'Directory', brandSubtitle:'People management', workspace:'Workspace', users:'Users', nav:'User directory', overview:'Overview',
  localDemo:'Local demo', publicDemo:'Browser demo', demoBannerTitle:'Interactive public demo', demoBannerText:'All records are fictional and stored only in this browser. Use example.test email addresses, not real personal data. Changes are not shared with anyone.', demoFormNote:'Use fictional names, @example.test email addresses and fictional dates only. This record stays in your browser.', resetDemo:'Reset demo', resetTitle:'Reset this browser’s demo?', resetDescription:'This replaces only this browser’s demo records with the original twelve examples. Your language preference stays the same.', resetSuccess:'Demo restored to the original twelve records.', demoFooter:'Browser-only portfolio demo · Fictional data · No account, backend, or shared data.', fictional:'Use fictional records only.', portfolio:'Portfolio demo', language:'Interface language',
  headingEyebrow:'PEOPLE DIRECTORY', heading:'User directory', tagline:'Manage records, organize roles, and track directory status in one place.',
  add:'Add user', total:'Total users', active:'Active users', invited:'Invited users', inactive:'Inactive users',
  quickFilter:'Select a card to filter users by status.', percentActive:'active', roleDistribution:'Role distribution', roleHint:'Directory records by assigned role',
  roleUnavailable:'Role data unavailable', allUsers:'All users', filteredUsers:'Matching users', directoryHint:'Search, filter and manage your directory.',
  refresh:'Refresh data', search:'Search users', searchPlaceholder:'Search name, email or username…',
  filterRole:'Filter by role', allRoles:'All roles', filterStatus:'Filter by status', allStatuses:'All statuses', sort:'Sort users',
  newest:'Newest first', oldest:'Oldest first', nameAZ:'Name A–Z', nameZA:'Name Z–A', clear:'Clear filters',
  dismiss:'Dismiss notification', loadFailed:'Could not load users', retry:'Retry', loading:'Loading the directory…',
  nameUsername:'Name / username', email:'Email', role:'Role', status:'Status', added:'Added', actions:'Actions',
  edit:'Edit', editUser:'Edit user', delete:'Delete', deleteUser:'Delete user', noMatches:'No matching users', noMatchesHint:'Try changing your search or filters.',
  empty:'Your directory is empty', emptyHint:'Add a fictional user to explore the workflow.', showing:'Showing', of:'of', userCount:'users',
  previous:'Previous', previousPage:'Previous page', next:'Next', nextPage:'Next page', pageSize:'Rows per page',
  footer:'Directory is a local portfolio project · Not a production identity or access-management system.',
  addTitle:'Add a user', deleteTitle:'Delete user?', close:'Close dialog', removeBefore:'Remove', removeAfter:'from this local directory? This cannot be undone.',
  fullName:'Full name', fullNamePlaceholder:'e.g. Alex Morgan', username:'Username', usernamePlaceholder:'e.g. alex.morgan',
  emailAddress:'Email address', birthDate:'Birth date', optional:'optional', roleDisclaimer:'Roles are directory labels, not authentication permissions.',
  cancel:'Cancel', save:'Save changes', working:'Working…', deleteSuccess:'User deleted.', addSuccess:'User added to the directory.', updateSuccess:'User updated.',
  roleNames:{Admin:'Admin',Member:'Member',Viewer:'Viewer'}, statusNames:{Active:'Active',Invited:'Invited',Inactive:'Inactive'},
  fieldErrors:{fullname:'Enter a name between 2 and 80 characters.', username:'Use 3–32 English letters, numbers, dots, underscores or hyphens.',email:'Enter a valid email address.',birthdate:'Enter a valid past date (1900 or later).',role:'Select a supported role.',status:'Select a supported status.'},
  apiErrors:{cross_site:'Cross-site mutations are not allowed.',route_not_found:'Route not found.',method_not_allowed:'Method not allowed.',not_found:'User not found. Refresh the directory.',conflict:'This username or email is already in use.',server_error:'The directory service could not complete the request.',invalid_id:'Invalid user ID.',unsupported_media:'JSON request body required.',body_too_large:'Request body is too large.',bad_json:'Invalid JSON request.',one_object:'Only one JSON object is allowed.',validation:'Please correct the highlighted fields.',invalid_pagination:'Invalid pagination parameters.',invalid_filter:'Invalid search, filter or sort.',unavailable:'The directory is temporarily unavailable. Please retry.', demo_email:'For this public demo, please use an @example.test email address.', demo_limit:'This browser demo supports up to 200 records. Delete a sample record or reset the demo.', storage_unavailable:'Browser storage is unavailable. Allow local storage for this demo and try again.', storage_corrupt:'The saved demo records could not be read. Reset the demo to restore the examples.'},
};
const tr: typeof en = {
  title:'Rehber · Kullanıcı yönetimi', publicTitle:'Rehber · Tarayıcı demosu', publicDescription:'Yalnızca bu tarayıcıda saklanan etkileşimli örnek kullanıcı rehberi. Hesap, sunucu veya paylaşılan veri yoktur.', description:'Next.js, Go ve SQLite ile geliştirilen yerel kullanıcı yönetimi paneli.',
  brand:'Rehber', brandSubtitle:'Kullanıcı yönetimi', workspace:'Çalışma alanı', users:'Kullanıcılar', nav:'Kullanıcı rehberi', overview:'Genel bakış',
  localDemo:'Yerel demo', publicDemo:'Tarayıcı demosu', demoBannerTitle:'Herkese açık demo', demoBannerText:'Kayıtlar örnektir ve yalnızca bu tarayıcıda saklanır. Gerçek kişisel veriler yerine example.test e-posta adresleri kullanın. Değişiklikleri başka kimse görmez.', demoFormNote:'Yalnızca örnek ad, @example.test e-posta adresi ve örnek tarih kullanın. Bu kayıt tarayıcınızda kalır.', resetDemo:'Demoyu sıfırla', resetTitle:'Bu tarayıcıdaki demo sıfırlansın mı?', resetDescription:'Yalnızca bu tarayıcıdaki demo kayıtları ilk on iki örnekle değiştirilir. Dil tercihiniz korunur.', resetSuccess:'Demo ilk on iki kayda döndürüldü.', demoFooter:'Yalnızca tarayıcıda çalışan portföy demosu · Örnek veriler · Hesap, sunucu veya paylaşılan veri yoktur.', fictional:'Yalnızca örnek veriler kullanın.', portfolio:'Portföy demosu', language:'Arayüz dili',
  headingEyebrow:'KULLANICI REHBERİ', heading:'Kullanıcı rehberi', tagline:'Kayıtları yönetin, rolleri düzenleyin ve kullanıcı durumlarını tek yerden takip edin.',
  add:'Kullanıcı ekle', total:'Toplam kullanıcı', active:'Aktif kullanıcı', invited:'Davet edildi', inactive:'Pasif kullanıcı',
  quickFilter:'Duruma göre filtrelemek için bir karta tıklayın.', percentActive:'aktif', roleDistribution:'Rol dağılımı', roleHint:'Atanan role göre kullanıcı kayıtları',
  roleUnavailable:'Rol verileri kullanılamıyor', allUsers:'Tüm kullanıcılar', filteredUsers:'Eşleşen kullanıcılar', directoryHint:'Rehberinizde arama yapın, filtreleyin ve kayıtları yönetin.',
  refresh:'Verileri yenile', search:'Kullanıcı ara', searchPlaceholder:'Ad, e-posta veya kullanıcı adıyla ara…',
  filterRole:'Role göre filtrele', allRoles:'Tüm roller', filterStatus:'Duruma göre filtrele', allStatuses:'Tüm durumlar', sort:'Kullanıcıları sırala',
  newest:'En yeni kayıtlar', oldest:'En eski kayıtlar', nameAZ:'Ada göre A–Z', nameZA:'Ada göre Z–A', clear:'Filtreleri temizle',
  dismiss:'Bildirimi kapat', loadFailed:'Kullanıcılar yüklenemedi', retry:'Tekrar dene', loading:'Rehber yükleniyor…',
  nameUsername:'Ad / kullanıcı adı', email:'E-posta', role:'Rol', status:'Durum', added:'Eklenme tarihi', actions:'İşlemler',
  edit:'Düzenle', editUser:'Kullanıcıyı düzenle', delete:'Sil', deleteUser:'Kullanıcıyı sil', noMatches:'Eşleşen kullanıcı bulunamadı', noMatchesHint:'Aramanızı veya filtrelerinizi değiştirmeyi deneyin.',
  empty:'Rehberiniz boş', emptyHint:'İş akışını denemek için örnek bir kullanıcı ekleyin.', showing:'Gösterilen', of:'/', userCount:'kullanıcı',
  previous:'Önceki', previousPage:'Önceki sayfa', next:'Sonraki', nextPage:'Sonraki sayfa', pageSize:'Sayfa başına kayıt',
  footer:'Rehber yerel bir portföy projesidir · Canlı bir kimlik veya erişim yönetimi sistemi değildir.',
  addTitle:'Kullanıcı ekle', deleteTitle:'Kullanıcı silinsin mi?', close:'Pencereyi kapat', removeBefore:'', removeAfter:'yerel rehberden silinsin mi? Bu işlem geri alınamaz.',
  fullName:'Ad soyad', fullNamePlaceholder:'örn. Deniz Kaya', username:'Kullanıcı adı', usernamePlaceholder:'örn. deniz.kaya',
  emailAddress:'E-posta adresi', birthDate:'Doğum tarihi', optional:'isteğe bağlı', roleDisclaimer:'Roller yalnızca kullanıcı etiketleridir; erişim yetkisi sağlamaz.',
  cancel:'Vazgeç', save:'Değişiklikleri kaydet', working:'İşleniyor…', deleteSuccess:'Kullanıcı silindi.', addSuccess:'Kullanıcı rehbere eklendi.', updateSuccess:'Kullanıcı güncellendi.',
  roleNames:{Admin:'Yönetici',Member:'Üye',Viewer:'Görüntüleyici'}, statusNames:{Active:'Aktif',Invited:'Davet edildi',Inactive:'Pasif'},
  fieldErrors:{fullname:'2–80 karakter arasında bir ad soyad girin.',username:'3–32 İngilizce harf, rakam, nokta, alt çizgi veya kısa çizgi kullanın.',email:'Geçerli bir e-posta adresi girin.',birthdate:'1900 veya sonrası için geçerli bir geçmiş tarih girin.',role:'Geçerli bir rol seçin.',status:'Geçerli bir durum seçin.'},
  apiErrors:{cross_site:'Siteler arası değişiklik isteklerine izin verilmiyor.',route_not_found:'İstek adresi bulunamadı.',method_not_allowed:'Bu istek yöntemine izin verilmiyor.',not_found:'Kullanıcı bulunamadı. Rehberi yenileyin.',conflict:'Bu kullanıcı adı veya e-posta adresi zaten kullanılıyor.',server_error:'Rehber hizmeti isteği tamamlayamadı.',invalid_id:'Geçersiz kullanıcı kimliği.',unsupported_media:'JSON biçiminde bir istek gerekli.',body_too_large:'İstek boyutu çok büyük.',bad_json:'Geçersiz JSON isteği.',one_object:'Yalnızca bir JSON nesnesi gönderilebilir.',validation:'Lütfen işaretli alanları düzeltin.',invalid_pagination:'Sayfalama değerleri geçersiz.',invalid_filter:'Arama, filtre veya sıralama seçimi geçersiz.',unavailable:'Rehber geçici olarak kullanılamıyor. Lütfen tekrar deneyin.', demo_email:'Bu açık demoda @example.test uzantılı örnek bir e-posta adresi kullanın.', demo_limit:'Bu tarayıcı demosu en fazla 200 kayıt destekler. Bir örnek kaydı silin veya demoyu sıfırlayın.', storage_unavailable:'Tarayıcı depolama alanı kullanılamıyor. Bu demo için yerel depolamaya izin verip tekrar deneyin.', storage_corrupt:'Saklanan demo kayıtları okunamadı. Örnekleri geri yüklemek için demoyu sıfırlayın.'},
};
export type Copy = typeof en;
export type Feedback = keyof Pick<Copy,'deleteSuccess'|'addSuccess'|'updateSuccess'|'resetSuccess'>;
export const copy = (locale: Locale) => locale === 'tr' ? tr : en;
const key = 'directory.ui.language';
const signal = 'directory:language-changed';
let fallback: Locale = 'en';
function readLocale(): Locale {
  try {
    const value = window.localStorage.getItem(key);
    if (value === 'en' || value === 'tr') return value;
  } catch { /* storage may be unavailable */ }
  return fallback;
}
function subscribe(listener: () => void) {
  window.addEventListener(signal, listener);
  window.addEventListener('storage', listener);
  return () => { window.removeEventListener(signal,listener);window.removeEventListener('storage',listener); };
}
export function setLanguage(locale:Locale) {
  fallback=locale;
  try { window.localStorage.setItem(key,locale); } catch { /* storage unavailable */ }
  window.dispatchEvent(new Event(signal));
}
export function useLanguage(): Locale {
  return useSyncExternalStore(subscribe,readLocale,()=> 'en');
}
export function readableDate(value:string,locale:Locale) {
  if (!value) return '—';
  const date=new Date(value.slice(0,10)+'T00:00:00Z');
  return Number.isNaN(date.valueOf())?'—':new Intl.DateTimeFormat(locale==='tr'?'tr-TR':'en-US',{year:'numeric',month:'short',day:'numeric',timeZone:'UTC'}).format(date);
}
export function errorMessage(error:unknown,t:Copy): string {
  if (!(error instanceof ApiError)) return t.apiErrors.unavailable;
  if (Object.prototype.hasOwnProperty.call(t.apiErrors,error.code)) return t.apiErrors[error.code as keyof Copy['apiErrors']];
  // Older servers / network proxies may not provide a code. Never display
  // arbitrary upstream text, HTML or private details in the localized UI.
  if (error.status===409) return t.apiErrors.conflict;
  if (error.status===422) return t.apiErrors.validation;
  if (error.status===404) return t.apiErrors.not_found;
  return t.apiErrors.unavailable;
}
export function errorFields(error:unknown): (keyof UserInput)[] {
  if (!(error instanceof ApiError)) return [];
  return error.fields.filter((k):k is keyof UserInput=>Object.prototype.hasOwnProperty.call(en.fieldErrors,k));
}
export function validate(form:UserInput): (keyof UserInput)[] {
  const errors:(keyof UserInput)[]=[];
  const nameLength=Array.from(form.fullname.trim()).length;
  if (nameLength<2||nameLength>80) errors.push('fullname');
  if (!/^[A-Za-z0-9._-]{3,32}$/.test(form.username.trim())) errors.push('username');
  const email=form.email.trim();
  if (!/^\S+@[^\s@]+$/.test(email)||email.length>254) errors.push('email');
  if (form.birthdate) {
    const date=new Date(form.birthdate+'T00:00:00Z');
    if (Number.isNaN(date.valueOf())||date.getUTCFullYear()<1900||date>new Date()) errors.push('birthdate');
  }
  return errors;
}
