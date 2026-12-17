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
  btn.textContent = "PRIVACY & CONSENT";
  btn.style.cssText =
    "position:fixed;bottom:18px;right:18px;z-index:99999;background:#e0002b;color:#fff;border:3px solid #0a0a0a;border-radius:0;padding:10px 16px;font:700 12px/1 'Space Mono',ui-monospace,monospace;letter-spacing:0.06em;cursor:pointer;box-shadow:4px 4px 0 #0a0a0a;";
  host.appendChild(btn);

  var modal = document.createElement("div");
  modal.style.cssText =
    "display:none;position:fixed;bottom:70px;right:18px;z-index:99999;width:370px;max-width:92vw;background:#fffdf6;color:#0a0a0a;border:3px solid #0a0a0a;border-radius:0;padding:16px;font:13px/1.5 Inter,system-ui,sans-serif;box-shadow:6px 6px 0 #0a0a0a;";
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
      body: "Purpose-bound personal data processing notice under India DPDP Rules 2025 (Rule 3).",
      withdraw_text: "WITHDRAW CONSENT",
    };
    modal.innerHTML =
      '<div style="display:flex;justify-content:space-between;align-items:center;border-bottom:3px solid #0a0a0a;padding-bottom:8px;margin-bottom:10px;">' +
      '<strong style="font-size:13px;text-transform:uppercase;letter-spacing:0.04em;">' + esc(tr.title) + "</strong>" +
      '<select id="rsk-lang" style="border:2px solid #0a0a0a;background:#ffe500;color:#0a0a0a;border-radius:0;padding:2px 6px;font:700 11px monospace;">' +
      '<option value="en">EN</option><option value="hi">HI</option><option value="ta">TA</option>' +
      '<option value="kn">KN</option><option value="te">TE</option><option value="mr">MR</option>' +
      '<option value="bn">BN</option><option value="gu">GU</option></select></div>' +
      '<p style="margin:0 0 14px;color:#55524a;font-size:12.5px;">' + esc(tr.body) + "</p>" +
      '<div style="display:flex;gap:10px;">' +
      '<button id="rsk-grant" style="flex:1;background:#e0002b;color:#fff;border:3px solid #0a0a0a;border-radius:0;padding:8px;font:700 11px monospace;letter-spacing:0.05em;cursor:pointer;box-shadow:3px 3px 0 #0a0a0a;">GRANT CONSENT</button>' +
      '<button id="rsk-withdraw" style="flex:1;background:#fff;color:#0a0a0a;border:3px solid #0a0a0a;border-radius:0;padding:8px;font:700 11px monospace;letter-spacing:0.05em;cursor:pointer;box-shadow:3px 3px 0 #0a0a0a;">' +
      esc(tr.withdraw_text || "WITHDRAW") + "</button></div>" +
      '<div id="rsk-status" style="margin-top:10px;font:700 11px monospace;"></div>';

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
    var st = modal.querySelector("#rsk-status");
    if (st) {
      st.style.color = "#55524a";
      st.textContent = "RECORDING...";
    }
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
      .then(function (r) {
        return r.json().then(function (d) {
          if (!r.ok) {
            throw new Error((d && d.error) || "HTTP " + r.status);
          }
          return d;
        });
      })
      .then(function (d) {
        if (st) {
          st.style.color = "#0f7a3a";
          st.textContent = ep.toUpperCase() + " RECORDED · SEQ #" + d.seq_no;
        }
      })
      .catch(function (err) {
        if (st) {
          st.style.color = "#e0002b";
          st.textContent = "ERROR: " + (err && err.message ? err.message : "Request failed");
        }
      });
  }

  btn.onclick = function () {
    if (modal.style.display === "block") {
      modal.style.display = "none";
      return;
    }
    modal.style.display = "block";
    fetch(base + "/api/v1/notices")
      .then(function (r) {
        if (!r.ok) throw new Error("HTTP " + r.status);
        return r.json();
      })
      .then(function (d) {
        var list = d.notices || [];
        var match = list.find(function (n) { return n.purpose_code === purpose; }) || list[0];
        render(match);
      })
      .catch(function () { render(null); });
  };
})();
