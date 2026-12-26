from pydantic import SecretStr
from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    """環境変数から読み込む設定。接続文字列はログに出ないよう SecretStr で保持する。"""

    database_url: SecretStr
