import sys
import json

try:
    raw_payload = sys.stdin.read()
    payload     = json.loads(raw_payload)
    response = {
        "data": payload,
    }
    print(json.dumps(response))
    sys.stdout.flush()
except Exception as e:
    print(json.dumps({"error": str(e)}))
    sys.stdout.flush()

