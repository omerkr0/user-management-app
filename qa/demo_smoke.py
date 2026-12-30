"""Public static deployment smoke test: only fictional browser storage, no backend."""
import os
from pathlib import Path
from urllib.parse import urlparse
from playwright.sync_api import expect, sync_playwright

base=os.getenv("DIRECTORY_DEMO_URL","http://127.0.0.1:18142/user-management-app/")
assert base.endswith("/")
screens=os.getenv("DIRECTORY_SCREENSHOTS")
key="user-management-app.public-demo.v1"

def screenshot(page,name):
    if screens:
        Path(screens).mkdir(parents=True,exist_ok=True)
        page.screenshot(path=str(Path(screens)/name),full_page=True)

def attach(context):
    requests=[]
    context.on("request",lambda r:requests.append((r.url,r.method,r.resource_type)))
    def route_handler(route):
        url=route.request.url
        # Every asset must be same-origin and under the requested static
        # subpath. Block any attempted write or API/fetch before it happens.
        if not url.startswith(base) or route.request.method!='GET' or '/api/' in url or route.request.resource_type in ('xhr','fetch'):
            route.abort()
        else:
            route.continue_()
    context.route("**/*",route_handler)
    return requests

with sync_playwright() as p:
    chrome=p.chromium.launch(headless=True,executable_path=os.getenv("CHROMIUM_PATH") or None,args=['--no-sandbox'] if os.getenv("CHROMIUM_PATH") else [])
    context=chrome.new_context(viewport={'width':1440,'height':1000})
    first_requests=attach(context)
    page=context.new_page()
    page.set_default_timeout(10000)
    page.goto(base)
    expect(page.get_by_role("heading",name="Interactive public demo")).to_be_visible()
    expect(page.get_by_text("Showing",exact=False)).to_contain_text("1–6 of 12")
    expect(page).to_have_title("Directory · Public browser demo")
    expect(page.locator('link[rel="icon"]')).to_have_attribute('href',urlparse(base).path+'directory.svg')
    screenshot(page,"directory-public-en.png")
    page.get_by_role("button",name="Active users 8").click()
    expect(page.get_by_text("Showing",exact=False)).to_contain_text("of 8")
    page.get_by_role("button",name="Clear filters").click()
    page.get_by_role("button",name="Add user",exact=True).click()
    dialog=page.get_by_role("dialog")
    dialog.get_by_label("Full name").fill("Fictional Test")
    dialog.get_by_label("Username").fill("fictional.test")
    dialog.get_by_label("Email address").fill("fictional@example.com")
    dialog.get_by_role("button",name="Add user").click()
    expect(dialog.get_by_role("alert")).to_contain_text("use an @example.test")
    dialog.get_by_label("Email address").fill("fictional.test@example.test")
    dialog.get_by_role("combobox",name="Role").select_option("Viewer")
    dialog.get_by_role("button",name="Add user").click()
    expect(page.get_by_text("User added to the directory.")).to_be_visible()
    page.reload()
    expect(page.get_by_role("button",name="Edit Fictional Test")).to_be_visible()
    expect(page.get_by_text("Showing",exact=False)).to_contain_text("of 13")
    assert page.evaluate("(key) => JSON.parse(localStorage.getItem(key)).users.length",key)==13
    # A second independent browser context starts with the original demo only.
    second=chrome.new_context()
    second_requests=attach(second)
    other=second.new_page()
    other.goto(base)
    expect(other.get_by_text("Showing",exact=False)).to_contain_text("of 12")
    expect(other.get_by_role("button",name="Edit Fictional Test")).to_have_count(0)
    # TR mobile mode uses the same canonical saved values and retains language.
    page.get_by_role("button",name="Türkçe").click()
    expect(page.get_by_role("heading",name="Herkese açık demo")).to_be_visible()
    expect(page.locator("html")).to_have_attribute("lang","tr")
    page.reload()
    expect(page).to_have_title("Rehber · Tarayıcı demosu")
    expect(page.get_by_role("heading",name="Herkese açık demo")).to_be_visible()
    page.set_viewport_size({'width':390,'height':844})
    expect(page.locator(".mobile-records")).to_be_visible()
    assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
    screenshot(page,"directory-public-tr-mobile.png")
    card=page.locator(".user-card").filter(has=page.get_by_role("button",name="Fictional Test adlı kullanıcıyı düzenle"))
    expect(card.get_by_text("Görüntüleyici",exact=True)).to_be_visible()
    page.get_by_role("button",name="Fictional Test adlı kullanıcıyı düzenle").click()
    dialog.get_by_label("Ad soyad").fill("Örnek Kullanıcı")
    dialog.get_by_role("combobox",name="Durum").select_option("Inactive")
    dialog.get_by_role("button",name="Değişiklikleri kaydet").click()
    expect(page.get_by_text("Kullanıcı güncellendi.")).to_be_visible()
    page.get_by_role("searchbox",name="Kullanıcı ara").fill("ÖRNEK")
    expect(page.get_by_text("Gösterilen",exact=False)).to_contain_text("1–1")
    expect(page.locator(".mobile-records").get_by_text("Pasif",exact=True)).to_be_visible()
    page.get_by_role("button",name="Kullanıcı ekle",exact=True).click()
    dialog.get_by_label("Ad soyad").fill("Diğer Örnek")
    dialog.get_by_label("Kullanıcı adı").fill("FICTIONAL.TEST")
    dialog.get_by_label("E-posta adresi").fill("other@example.test")
    dialog.get_by_role("button",name="Kullanıcı ekle").click()
    expect(dialog.get_by_role("alert")).to_contain_text("zaten kullanılıyor")
    dialog.get_by_role("button",name="Vazgeç").click()
    page.get_by_role("button",name="Örnek Kullanıcı adlı kullanıcıyı sil").click()
    dialog.get_by_role("button",name="Kullanıcıyı sil").click()
    expect(page.get_by_role("heading",name="Eşleşen kullanıcı bulunamadı")).to_be_visible()
    page.get_by_role("button",name="Filtreleri temizle").first.click()
    expect(page.get_by_text("Gösterilen",exact=False)).to_contain_text("/ 12 kullanıcı")
    # Ensure reset requires explicit confirmation, preserves language and
    # unrelated browser storage, and only overwrites this demo's records.
    page.evaluate("localStorage.setItem('unrelated-app-marker','untouched')")
    page.get_by_role("button",name="Demoyu sıfırla").click()
    expect(dialog.get_by_role("heading",name="Bu tarayıcıdaki demo sıfırlansın mı?")).to_be_visible()
    dialog.get_by_role("button",name="Vazgeç").click()
    expect(page.get_by_role("heading",name="Herkese açık demo")).to_be_visible()
    page.get_by_role("button",name="Demoyu sıfırla").click()
    dialog.get_by_role("button",name="Demoyu sıfırla").click()
    expect(page.get_by_text("Demo ilk on iki kayda döndürüldü.")).to_be_visible()
    assert page.evaluate("localStorage.getItem('unrelated-app-marker')")=="untouched"
    assert page.evaluate("localStorage.getItem('directory.ui.language')")=="tr"
    # Simulate damage in this browser only. It is not overwritten silently.
    page.evaluate("(key) => localStorage.setItem(key,'broken-demo-data')",key)
    page.reload()
    expect(page.get_by_role("heading",name="Kullanıcılar yüklenemedi")).to_be_visible()
    expect(page.locator(".directory-panel").get_by_role("alert")).to_contain_text("Saklanan demo kayıtları okunamadı.")
    assert page.evaluate("(key) => localStorage.getItem(key)",key)=="broken-demo-data"
    page.get_by_role("button",name="Demoyu sıfırla").click()
    dialog.get_by_role("button",name="Demoyu sıfırla").click()
    expect(page.get_by_text("Gösterilen",exact=False)).to_contain_text("/ 12 kullanıcı")
    assert page.evaluate("(key) => JSON.parse(localStorage.getItem(key)).users.length",key)==12
    assert other.evaluate("(key) => JSON.parse(localStorage.getItem(key)).users.length",key)==12
    assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
    all_requests=first_requests+second_requests
    assert all_requests
    assert all(url.startswith(base) and method=='GET' and '/api/' not in url and kind not in ('xhr','fetch') for url,method,kind in all_requests),all_requests
    print(f"PASS: static subpath; {len(all_requests)} same-origin GET static resource requests, zero API/fetch/write/external requests; browser isolation, reload persistence, reserved email, EN/TR mobile CRUD, filters, reset and corrupt storage recovery")
    chrome.close()
