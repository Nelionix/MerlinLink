"""Run against the local demo. Router data is simulated for both devices."""
from pathlib import Path
import re
import shutil
from playwright.sync_api import sync_playwright, expect

URL = "http://127.0.0.1:8787/"
UI = Path(__file__).resolve().parents[1] / "ui"
MODELS = {"RT-AX88U": "rt-ax88u.svg", "TUF-AX5400": "tuf-ax5400.svg"}
TITLES = {"ru": "Обзор", "en": "Overview", "de": "Übersicht"}


def check_text(page, code):
    assert page.locator("html").get_attribute("lang") == code
    text = page.locator("body").inner_text().replace("Русский","")  # Native language selector
    assert "undefined" not in text and "{n}" not in text, text
    if code != "ru":
        assert not re.search("[а-яА-ЯёЁ]", text), text


def check_model(page, model, image):
    status = page.request.get(URL + "api/status", headers={"X-Merlin-Link": "1"}).json()
    status.update(Demo=False, Paired=True, Phase="connected", GCM=True,
                  Events=["12:31:25  Агент запущен", "12:31:28  UniFi · подключено",
                          "12:31:27  Получена конфигурация UniFi · сетей 2. Профили применяются вручную."],
                  Problem="контроллер ответил HTTP 503")
    status["Device"].update(Model=model, Warnings=["Нет списка клиентов eth7"])
    page.route("**/api/status", lambda route: route.fulfill(json=status))
    page.route("**/api/action", lambda route: route.fulfill(
        status=409, json={"error": "ошибка проверки wl0.2_ssid, исходные значения восстановлены"}))
    page.goto(URL)
    expect(page.locator("#hardware img")).to_have_attribute("src", "/" + image)
    page.locator("#hardware img").evaluate("img=>img.decode()")
    assert page.locator("#hardware img").evaluate("img=>img.naturalWidth===600")
    assert page.request.get(URL + image).body() == (UI / image).read_bytes()
    assert page.evaluate("""Object.values(labels).every(row =>
      Object.keys(locales).every(lang => !!row[lang]))""")
    for lang in TITLES:
        page.select_option("#language", lang)
        page.locator('nav a[href="#overview"]').click()
        expect(page.locator("h1")).to_have_text(TITLES[lang])
        expect(page.locator("#notice")).to_contain_text("eth7")
        check_text(page, lang)
        page.locator('nav a[href="#networks"]').click()
        for kind in ("guest","iot"):
            page.click(f'[data-edit="{kind}"]')
            check_text(page, lang)
            page.fill("#ssid", "Public")
            page.fill("#password", "test-pass")
            page.click("#submit")
            expect(page.locator("#formerror")).to_contain_text("wl0.2_ssid")
            check_text(page, lang)
            page.click("#cancel")
        page.click('nav a[href="#control"]')
        check_text(page, lang)
        page.click("#forget")
        check_text(page, lang)
        page.click("#cancel")
        for w in (320,390,800,1024,1440):
            page.set_viewport_size({"width":w,"height":920})
            for tab in ("overview","clients","networks","control"):
                page.evaluate("tab=>location.hash=tab", tab)
                expect(page.locator("#"+tab)).to_be_visible()
                assert page.evaluate("document.body.scrollWidth <= innerWidth"),(w,lang,tab)
                check_text(page, lang)
    page.click('nav a[href="#clients"]')
    page.fill("#search","Pixel")
    page.select_option("#band","na")
    page.select_option("#language","en")
    expect(page.locator("#search")).to_have_value("Pixel")
    expect(page.locator("#band")).to_have_value("na")
    expect(page.locator("#clientList tbody tr")).to_have_count(1)
    page.reload()
    expect(page.locator("#language")).to_have_value("en")
    expect(page.locator("h1")).to_have_text("Clients")
    page.click("#lock")
    page.select_option("#language","de")
    expect(page.locator("#login h2")).to_have_text("Bei Merlin Link anmelden")
    page.unroute("**/api/status")
    page.route("**/api/status",lambda route: route.fulfill(status=401,body="authorization required"))
    page.fill("#token","invalid-key")
    page.click("#login button")
    expect(page.locator("#autherror")).to_contain_text("Ungültiger")
    page.select_option("#language","en")
    expect(page.locator("#autherror")).to_contain_text("Invalid access key")


with sync_playwright() as pw:
    browser=pw.chromium.launch(executable_path=shutil.which("chromium"))
    errors=[]
    for locale,lang in [("de-AT","de"),("en-US","en"),("ru-RU","ru"),("fr-FR","en")]:
        page=browser.new_page(locale=locale)
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.goto(URL)
        expect(page.locator("h1")).to_have_text(TITLES[lang])
        page.close()
    for model,image in MODELS.items():
        page=browser.new_page(locale="ru-RU")
        page.set_default_timeout(4000)
        page.on("pageerror", lambda e: errors.append(str(e)))
        check_model(page,model,image)
        page.close()
    assert not errors, errors
    browser.close()
    print("OK: 2 models, 3 languages, locale fallback, 120 viewport checks, login and API diagnostics")
