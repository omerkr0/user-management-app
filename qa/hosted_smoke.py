"""Real hosted Go + SQLite + Next frontend HTTPS smoke against a temporary DB.
Requires the compiled Go binary and frontend/out from npm run build:hosted.
The local TLS reverse proxy models the hosting provider terminating HTTPS;
the real Go server binds only loopback in this test.
"""
import http.client
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import os
from pathlib import Path
import socket
import ssl
import subprocess
import tempfile
import threading
import time
from urllib.request import urlopen
from playwright.sync_api import expect, sync_playwright

binary=Path(os.getenv("DIRECTORY_HOSTED_BINARY","/tmp/directory-public-v4")).resolve()
static=Path(os.getenv("DIRECTORY_STATIC_DIR","frontend/out")).resolve()
screens=os.getenv("DIRECTORY_SCREENSHOTS")

def shot(page,name):
    if screens:
        Path(screens).mkdir(parents=True,exist_ok=True)
        page.screenshot(path=str(Path(screens)/name),full_page=True)

with tempfile.TemporaryDirectory(prefix="directory-hosted-smoke-") as tmp:
    root=Path(tmp)
    with socket.socket() as sock:
        sock.bind(("127.0.0.1",0));backend_port=sock.getsockname()[1]
    class Proxy(BaseHTTPRequestHandler):
        protocol_version="HTTP/1.1"
        def log_message(self,*args): pass
        def relay(self):
            length=int(self.headers.get("Content-Length","0"))
            body=self.rfile.read(length) if length else None
            headers={k:v for k,v in self.headers.items() if k.lower() not in ("connection","transfer-encoding","proxy-connection","keep-alive")}
            connection=http.client.HTTPConnection("127.0.0.1",backend_port,timeout=12)
            try:
                connection.request(self.command,self.path,body=body,headers=headers)
                response=connection.getresponse()
                data=response.read()
                self.send_response(response.status)
                for key,value in response.getheaders():
                    if key.lower() not in ("transfer-encoding","connection","content-length","server","date"):
                        self.send_header(key,value)
                self.send_header("Content-Length",str(len(data)))
                self.end_headers()
                if self.command!="HEAD":self.wfile.write(data)
            finally: connection.close()
        do_GET=do_POST=do_PUT=do_DELETE=do_HEAD=relay
    proxy=ThreadingHTTPServer(("127.0.0.1",0),Proxy)
    origin=f"https://127.0.0.1:{proxy.server_port}"
    subprocess.run(["openssl","req","-x509","-newkey","rsa:2048","-sha256","-days","1","-nodes",
      "-keyout",str(root/"tls.key"),"-out",str(root/"tls.crt"),"-subj","/CN=localhost","-addext","subjectAltName=IP:127.0.0.1"],
      check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);tls.load_cert_chain(root/"tls.crt",root/"tls.key")
    proxy.socket=tls.wrap_socket(proxy.socket,server_side=True)
    threading.Thread(target=proxy.serve_forever,daemon=True).start()
    data=root/"volume";data.mkdir()
    logs=open(root/"backend.log","w+")
    process=None
    def start():
        global process
        env=dict(os.environ,DIRECTORY_MODE="public",PUBLIC_BIND_HOST="127.0.0.1",PUBLIC_ORIGIN=origin,
          PUBLIC_STATIC_DIR=str(static),PUBLIC_DATA_DIR=str(data),PORT=str(backend_port))
        process=subprocess.Popen([str(binary)],env=env,stdout=logs,stderr=logs)
        for _ in range(100):
            if process.poll() is not None:
                logs.seek(0);raise RuntimeError("Public backend failed to start: "+logs.read())
            try:
                with urlopen(f"http://127.0.0.1:{backend_port}/health",timeout=.5) as response:
                    if response.status==200:return
            except OSError:pass
            time.sleep(.1)
        raise RuntimeError("Public backend health check timed out")
    def stop():
        global process
        if process and process.poll() is None:
            process.terminate();process.wait(timeout=10)
        process=None
    try:
        start()
        with sync_playwright() as playwright:
            browser=playwright.chromium.launch(headless=True,executable_path=os.getenv("CHROMIUM_PATH") or None,args=["--no-sandbox"] if os.getenv("CHROMIUM_PATH") else [])
            first=browser.new_context(viewport={"width":1440,"height":1000},ignore_https_errors=True)
            second=browser.new_context(viewport={"width":1440,"height":1000},ignore_https_errors=True)
            requests=[];errors=[]
            for context in (first,second):
                context.on("request",lambda r:requests.append((r.url,r.method,r.resource_type)))
            page=first.new_page();other=second.new_page()
            for tab in (page,other):
                tab.on("pageerror",lambda err:errors.append(str(err)))
                tab.on("console",lambda msg:errors.append(msg.text) if "Content Security Policy" in msg.text and "violat" in msg.text.lower() else None)
                tab.set_default_timeout(10000)
                tab.goto(origin+"/")
                expect(tab.get_by_role("heading",name="Server-backed demo workspace")).to_be_visible()
                expect(tab.get_by_text("Showing",exact=False)).to_contain_text("1–6 of 12")
            expect(page).to_have_title("Directory · Server-backed public demo")
            cookies=first.cookies()
            c=next(c for c in cookies if c["name"]=="__Host-directory_demo")
            c2=next(c for c in second.cookies() if c["name"]=="__Host-directory_demo")
            assert c["httpOnly"] and c["secure"] and c["sameSite"]=="Strict" and c["path"]=="/"
            assert c["value"]!=c2["value"]
            assert not page.evaluate("document.cookie.includes('__Host-directory_demo')")
            assert page.evaluate("localStorage.getItem('user-management-app.public-demo.v1')") is None
            shot(page,"directory-hosted-en.png")
            page.get_by_role("button",name="Add user",exact=True).click()
            dialog=page.get_by_role("dialog")
            assert dialog.locator("#birthdate").count()==0
            dialog.get_by_label("Full name").fill("Fictional Hosted")
            dialog.get_by_label("Username").fill("fictional.hosted")
            dialog.get_by_label("Email address").fill("fictional@example.com")
            dialog.get_by_role("button",name="Add user").click()
            expect(dialog.get_by_role("alert")).to_contain_text("use an @example.test")
            dialog.get_by_label("Email address").fill("fictional.hosted@example.test")
            dialog.get_by_role("combobox",name="Role").select_option("Viewer")
            dialog.get_by_role("button",name="Add user").click()
            expect(page.get_by_text("User added to the directory.")).to_be_visible()
            expect(page.get_by_text("Showing",exact=False)).to_contain_text("of 13")
            # The real API exposes the new row to its owner only.
            result=page.evaluate("""async()=>await (await fetch('/api/users?q=fictional.hosted')).json()""")
            assert result["total"]==1
            user_id=result["items"][0]["id"]
            cross=other.evaluate("""async id=>{
              const route='/api/users/'+id;
              const payload={username:'cross.attempt',fullname:'Fake',email:'cross@example.test',birthdate:'',role:'Member',status:'Active'};
              return Promise.all([fetch(route).then(r=>r.status),fetch(route,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)}).then(r=>r.status),fetch(route,{method:'DELETE'}).then(r=>r.status)])
            }""",user_id)
            assert cross==[404,404,404],cross
            # Restart the actual Go process with the same dedicated SQLite path.
            stop();start()
            page.reload();other.reload()
            expect(page.get_by_role("button",name="Edit Fictional Hosted")).to_be_visible()
            expect(page.get_by_text("Showing",exact=False)).to_contain_text("of 13")
            expect(other.get_by_text("Showing",exact=False)).to_contain_text("of 12")
            assert first.cookies()[0]["value"]==c["value"]
            # Another workspace gets its own state and survives the owner's reset.
            other.get_by_role("button",name="Add user",exact=True).click()
            d2=other.get_by_role("dialog")
            d2.get_by_label("Full name").fill("Second Workspace")
            d2.get_by_label("Username").fill("second.workspace")
            d2.get_by_label("Email address").fill("second.workspace@example.test")
            d2.get_by_role("button",name="Add user").click()
            expect(other.get_by_text("User added to the directory.")).to_be_visible()
            page.get_by_role("button",name="Türkçe").click()
            page.reload()
            expect(page.locator("html")).to_have_attribute("lang","tr")
            expect(page).to_have_title("Rehber · Sunucu tabanlı açık demo")
            page.set_viewport_size({"width":390,"height":844})
            expect(page.locator(".mobile-records")).to_be_visible()
            assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
            shot(page,"directory-hosted-tr-mobile.png")
            page.get_by_role("button",name="Fictional Hosted adlı kullanıcıyı düzenle").click()
            dialog.get_by_label("Ad soyad").fill("Örnek Kullanıcı")
            dialog.get_by_role("combobox",name="Durum").select_option("Inactive")
            dialog.get_by_role("button",name="Değişiklikleri kaydet").click()
            expect(page.get_by_text("Kullanıcı güncellendi.")).to_be_visible()
            page.get_by_role("searchbox",name="Kullanıcı ara").fill("ÖRNEK")
            expect(page.get_by_text("Gösterilen",exact=False)).to_contain_text("1–1")
            expect(page.locator(".mobile-records").get_by_text("Pasif",exact=True)).to_be_visible()
            page.get_by_role("button",name="Kullanıcı ekle",exact=True).click()
            dialog.get_by_label("Ad soyad").fill("Örnek Taklit")
            dialog.get_by_label("Kullanıcı adı").fill("FICTIONAL.HOSTED")
            dialog.get_by_label("E-posta adresi").fill("taklit@example.test")
            dialog.get_by_role("button",name="Kullanıcı ekle").click()
            expect(dialog.get_by_role("alert")).to_contain_text("zaten kullanılıyor")
            dialog.get_by_role("button",name="Vazgeç").click()
            page.get_by_role("button",name="Örnek Kullanıcı adlı kullanıcıyı sil").click()
            dialog.get_by_role("button",name="Kullanıcıyı sil").click()
            expect(page.get_by_role("heading",name="Eşleşen kullanıcı bulunamadı")).to_be_visible()
            page.get_by_role("button",name="Filtreleri temizle").first.click()
            page.get_by_role("button",name="Demoyu sıfırla").click()
            expect(dialog.get_by_role("heading",name="Demo alanınız sıfırlansın mı?")).to_be_visible()
            dialog.get_by_role("button",name="Demoyu sıfırla").click()
            expect(page.get_by_text("Demo alanınız ilk on iki kayda döndürüldü.")).to_be_visible()
            expect(page.get_by_text("Gösterilen",exact=False)).to_contain_text("/ 12 kullanıcı")
            other.reload()
            expect(other.get_by_role("button",name="Edit Second Workspace")).to_be_visible()
            expect(other.get_by_text("Showing",exact=False)).to_contain_text("of 13")
            assert not errors,errors
            assert all(url.startswith(origin+"/") for url,method,kind in requests),requests
            assert any("/api/users" in url and method=="POST" for url,method,kind in requests)
            assert any("/api/users/" in url and method=="PUT" for url,method,kind in requests)
            assert any("/api/users/" in url and method=="DELETE" for url,method,kind in requests)
            assert any("/api/reset" in url and method=="POST" for url,method,kind in requests)
            browser.close()
        rss=Path(f"/proc/{process.pid}/status")
        if rss.exists():
            mem=next((line for line in rss.read_text().splitlines() if line.startswith("VmRSS:")),"VmRSS unavailable")
            print("Go process RSS in local test:",mem)
        print("PASS: real HTTPS frontend+Go SQLite API, secure isolated cookies, CRUD/search/reset in EN/TR, exact cross-session ID denial, persistence across Go restart, no external requests, no CSP/JS violations")
    finally:
        stop();proxy.shutdown();proxy.server_close();logs.close()
