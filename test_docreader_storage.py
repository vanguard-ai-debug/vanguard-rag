import sys
sys.path.append("/Users/jan/web/aegis-docreader")
from parser.storage import create_storage

config = {
    "provider": "minio",
    "endpoint": "s3.oss-cn-hangzhou.aliyuncs.com",
    "access_key_id": "a",
    "secret_access_key": "b",
    "bucket_name": "spotter-e2e-test"
}

storage = create_storage(config)
try:
    print("Uploading testing string...")
    url = storage.upload_bytes(b"hello test", ".txt")
    print("Success URL:", url)
except Exception as e:
    import traceback
    traceback.print_exc()
