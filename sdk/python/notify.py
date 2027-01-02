import os, uuid, requests
from urllib.parse import urlsplit

def send(event, user_id, resource_id, key=None, ttl=3600):
    url = os.getenv('NEXVARY_NOTIFY_URL', '')
    if os.getenv('NEXVARY_NOTIFY_ENABLED') != 'true':
        return False
    body = dict(type=event, ttl_seconds=ttl, recipient=dict(user_id=user_id),
                resource_id=resource_id, event_id=key or uuid.uuid4().hex)
    for _ in range(2):
        try:
            if urlsplit(url).hostname != '127.0.0.1' and not url.startswith('https://'):
                return False
            result = requests.post(url+'/api/v1/events', json=body, timeout=2,
                allow_redirects=False, headers={'Authorization':'Bearer '+os.environ['NEXVARY_NOTIFY_TOKEN']})
            if result.status_code < 500:
                return result.status_code == 202
        except (requests.RequestException, ValueError, KeyError):
            pass
    return False
