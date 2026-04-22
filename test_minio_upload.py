import sys
import os
from minio import Minio
import urllib3
import io

endpoint = os.environ.get("S3_ENDPOINT", "s3.oss-cn-hangzhou.aliyuncs.com")
if endpoint.startswith("https://"): endpoint = endpoint[8:]

client = Minio(endpoint, access_key="a", secret_key="b", secure=True)

class MyPoolManager(urllib3.PoolManager):
    def urlopen(self, method, url, redirect=True, **kw):
        print(f"URLOPEN CALLED: {method} {url}")
        return super().urlopen(method, url, redirect, **kw)

client._http = MyPoolManager()

try:
    print("Trying putting object directly...")
    client.put_object("spotter-e2e-test", "test.txt", io.BytesIO(b"a"), 1)
except Exception as e:
    pass
