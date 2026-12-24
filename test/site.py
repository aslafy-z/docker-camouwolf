import http.server


class Site(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Type", "text/html")
        if self.path == "/set":
            self.send_header("Set-Cookie", "session=kept; Max-Age=2592000; Path=/")
        self.end_headers()
        self.wfile.write(b"""<!doctype html><title>Test</title><style>body { margin: 0 } input { display: block; width: 100%; height: 200px }</style>
<input><p style="height: 4000px"></p><script>
const field = document.querySelector("input"); let clicked;
field.onclick = (e) => { clicked = e.isTrusted; };
</script>""")
        print(self.path, self.headers.get("Cookie"), flush=True)

    def log_message(self, *_):
        pass


http.server.HTTPServer(("0.0.0.0", 8000), Site).serve_forever()
