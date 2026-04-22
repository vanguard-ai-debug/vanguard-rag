from minio import Minio
client = Minio("s3.oss-cn-hangzhou.aliyuncs.com", access_key="a", secret_key="b")
print(dir(client._base_url))
print("is_aws_host:", client._base_url.is_aws_host)
