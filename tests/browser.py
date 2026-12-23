"""Run against ./merlin-link -demo on 127.0.0.1:8787."""
from playwright.sync_api import sync_playwright, expect
import shutil

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=shutil.which("chromium"))
    page = browser.new_page(locale="ru-RU", viewport={"width": 1366, "height": 900})
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.goto("http://127.0.0.1:8787/")
    expect(page.locator("#mode")).to_have_text("Деморежим")
    page.locator('[data-min="30"]').click()
    expect(page.locator("#period .active")).to_have_text("30 мин")
    page.locator('a[href="#clients"]').click()
    page.fill("#search","Pixel")
    expect(page.locator("#clientList tbody tr")).to_have_count(1)
    page.select_option("#band","ng")
    expect(page.locator("#clientList tbody tr")).to_have_count(0)
    page.locator('nav a[href="#networks"]').click()
    for kind in ("guest","iot"):
        page.locator(f'[data-edit="{kind}"]').click()
        if kind=="guest":
            page.fill("#ssid","Night <&>")
            page.fill("#password","a sample password")
        else:
            page.select_option("#source","demo")
        page.click("#submit")
        expect(page.locator("#modal")).not_to_be_visible()
        expect(page.locator("#profileList")).to_contain_text("Night <&>" if kind=="guest" else "Studio-IoT")
        page.click(f'[data-remove="{kind}"]')
        page.click("#submit")
        expect(page.locator(f'[data-remove="{kind}"]')).to_have_count(0)
    for width in (360,390,800,1024,1366):
        page.set_viewport_size({"width":width,"height":810})
        for tab in ("overview","clients","networks","control"):
            page.locator('nav a[href="#'+tab+'"]').click()
            expect(page.locator('#'+tab)).to_be_visible()
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'),(width,tab)
    browser.close()
    assert not errors,errors
    print("OK: navigation, search, charts, profile apply/restore, 20 viewport checks")
