(function () {
  var script = document.currentScript;
  if (!script) return;
  var base = (script.src || "").replace(/\/dpdp-consent\.js.*$/, "");
  var principalId = script.getAttribute("data-principal-id") || "GUEST-001";
  var purpose = script.getAttribute("data-purpose") || "DIAGNOSTIC_LAB_REPORT";
  var lang = script.getAttribute("data-lang") || "en";

  var host = document.createElement("div");
  host.id = "rakshak-dpdp-widget-root";
  document.body.appendChild(host);

  var btn = document.createElement("button");
  btn.textContent = "Manage / Withdraw Consent";
  btn.style.cssText =
    "position:fixed;bottom:18px;right:18px;z-index:99999;background:#1d4ed8;color:#fff;border:none;border-radius:8px;padding:10px 14px;font:500 13px/1 Inter,system-ui,sans-serif;cursor:pointer;box-shadow:0 4px 14px rgba(15,23,42,0.18);";
  host.appendChild(btn);

  var modal = document.createElement("div");
  modal.style.cssText =
    "display:none;position:fixed;bottom:68px;right:18px;z-index:99999;width:360px;max-width:92vw;background:#fff;color:#0f172a;border:1px solid #cbd5e1;border-radius:10px;padding:16px;font:13px/1.5 Inter,system-ui,sans-serif;box-shadow:0 12px 32px rgba(15,23,42,0.16);";
  host.appendChild(modal);

  function esc(str) {
    return String(str || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function render(notice) {
    var tr = (notice && notice.translations && (notice.translations[lang] || notice.translations.en)) || {
      title: purpose,
      body: "Purpose-bound personal data processing notice under DPDP Rule 3.",
      withdraw_text: "Withdraw Consent",
    };
    modal.innerHTML =
      '<div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;">' +
      '<strong style="font-size:14px;">' + esc(tr.title) + "</strong>" +
      '<select id="rsk-lang" style="border:1px solid #cbd5e1;border-radius:6px;padding:2px 6px;font-size:12px;">' +
      '<option value="en">EN</option><option value="hi">HI</option><option value="ta">TA</option>' +
      '<option value="kn">KN</option><option value="te">TE</option><option value="mr">MR</option>' +
      '<option value="bn">BN</option><option value="gu">GU</option></select></div>' +
      '<p style="margin:0 0 12px;color:#475569;font-size:12px;">' + esc(tr.body) + "</p>" +
      '<div style="display:flex;gap:8px;">' +
      '<button id="rsk-grant" style="flex:1;background:#1d4ed8;color:#fff;border:none;border-radius:6px;padding:8px;font-weight:600;cursor:pointer;">Grant Consent</button>' +
      '<button id="rsk-withdraw" style="flex:1;background:#ffe4e6;color:#be123c;border:1px solid #fecdd3;border-radius:6px;padding:8px;font-weight:600;cursor:pointer;">' +
      esc(tr.withdraw_text || "Withdraw") + "</button></div>" +
      '<div id="rsk-status" style="margin-top:8px;font-size:11px;color:#15803d;"></div>';

    var sel = modal.querySelector("#rsk-lang");
    if (sel) {
      sel.value = lang;
      sel.onchange = function () {
        lang = sel.value;
        render(notice);
      };
    }
    modal.querySelector("#rsk-grant").onclick = function () { submit("consent"); };
    modal.querySelector("#rsk-withdraw").onclick = function () { submit("withdraw"); };
  }

  function submit(ep) {
    fetch(base + "/api/v1/" + ep, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        principal_id: principalId,
        purpose_code: purpose,
        language_code: lang,
        channel: "embed-widget",
      }),
    })
      .then(function (r) { return r.json(); })
      .then(function (d) {
        var st = modal.querySelector("#rsk-status");
        if (st) st.textContent = ep.toUpperCase() + " recorded · seq #" + (d.seq_no || "ok");
      });
  }

  btn.onclick = function () {
    if (modal.style.display === "block") {
      modal.style.display = "none";
      return;
    }
    modal.style.display = "block";
    fetch(base + "/api/v1/notices")
      .then(function (r) { return r.json(); })
      .then(function (d) {
        var list = d.notices || [];
        var match = list.find(function (n) { return n.purpose_code === purpose; }) || list[0];
        render(match);
      })
      .catch(function () { render(null); });
  };
})();
