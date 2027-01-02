#!/usr/bin/python3
import json
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

class Handler(BaseHTTPRequestHandler):
    def respond(self, data):
        body = json.dumps(data).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        assert self.path == '/v1/models'
        self.respond({'data': [{'id': name}]})

if sys.argv[1:] == ['list']:
    print(json.dumps([dict(id='qwen', name='Fixture', installed=True, port=39791),
                      dict(id='second', name='Other', installed=True, port=39792)]))
else:
    assert sys.argv[1] == 'serve'
    name, port = {'qwen': ('Fixture', 39791), 'second': ('Other', 39792)}[sys.argv[2]]
    HTTPServer(('127.0.0.1', port), Handler).serve_forever()
