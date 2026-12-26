import psycopg
from pydantic import SecretStr


class Database:
    def __init__(self, url: SecretStr) -> None:
        self._url = url

    def ping(self) -> None:
        """接続できない場合は psycopg.Error を送出する。"""
        with psycopg.connect(self._url.get_secret_value(), connect_timeout=2) as conn:
            conn.execute("SELECT 1")
