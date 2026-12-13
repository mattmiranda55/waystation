// Package formembeds serves the script that puts signup forms on other websites.
package formembeds

import (
	"go.laravel.com/web"
)

// The script swaps each placeholder for an iframe of the hosted form and sizes the iframe to the form.
const script = `(function () {
  var origin = new URL(document.currentScript.src).origin;
  var frames = [];
  document.querySelectorAll('[data-waystation-form]').forEach(function (placeholder) {
    if (placeholder.querySelector('iframe')) return;
    var frame = document.createElement('iframe');
    frame.src = origin + '/f/' + encodeURIComponent(placeholder.getAttribute('data-waystation-form')) +
      '?embed=1&page=' + encodeURIComponent(location.href);
    frame.title = placeholder.getAttribute('data-title') || 'Signup form';
    frame.style.border = '0';
    frame.style.width = '100%';
    frame.height = '640';
    placeholder.appendChild(frame);
    frames.push(frame);
  });
  window.addEventListener('message', function (event) {
    if (event.origin !== origin || !event.data || event.data.type !== 'waystation:height') return;
    frames.forEach(function (frame) {
      if (frame.contentWindow === event.source) frame.height = String(event.data.height);
    });
  });
})();
`

func Show(r *web.Request) *web.Response {
	res := web.Text(script)
	res.Header.Set("Content-Type", "text/javascript; charset=utf-8")
	res.Header.Set("Cache-Control", "public, max-age=300")

	return res
}
