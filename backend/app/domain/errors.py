"""Alan hataları. HTTP bilgisi içermez; eşleme `api/errors.py` içindedir."""


class DomainError(Exception):
    """Tüm alan hatalarının tabanı."""


class NotFoundError(DomainError):
    """İstenen varlık zincirde yok."""


class InvalidInputError(DomainError):
    """Girdi biçimi geçersiz."""


class TransactionRejectedError(DomainError):
    """Düğüm işlemi kurallara aykırı buldu (mempool kabul etmedi)."""


class ChainUnavailableError(DomainError):
    """Zincir düğümüne ulaşılamıyor veya beklenmeyen yanıt verdi."""
