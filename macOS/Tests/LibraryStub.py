#!/usr/bin/python3
import json, sys, time
if sys.argv[1:] == ["list"]:
    print(json.dumps([dict(id="qwen",name="Qwen Test",port=18080,installed=True),
                      dict(id="inkling",name="Inkling Test",port=18082,installed=False,bytes=1234)]))
elif sys.argv[1:] == ["install","inkling"]:
    print("Downloading compatible base",flush=True)
    print("stored 0.01 GB",flush=True)
    time.sleep(20)
else:
    sys.exit(2)
