"""Пример трех шаблонов проектирования для оформления заказа."""

from dataclasses import dataclass, field
from typing import Callable, Protocol


@dataclass(frozen=True)
class Product:
    name: str
    price: int

    def __post_init__(self) -> None:
        if self.price < 0:
            raise ValueError("Цена не может быть отрицательной")


class ProductFactory:
    """Порождающий шаблон Фабричный метод."""

    CATALOG = {"книга": 500, "ручка": 50, "тетрадь": 100}

    def create(self, name: str) -> Product:
        if name not in self.CATALOG:
            raise ValueError(f"Неизвестный товар: {name}")
        return Product(name, self.CATALOG[name])


class Price(Protocol):
    def total(self) -> int: ...


@dataclass(frozen=True)
class BasePrice:
    amount: int

    def total(self) -> int:
        return self.amount


@dataclass(frozen=True)
class GiftWrap:
    """Структурный шаблон Декоратор."""

    wrapped: Price
    wrap_cost: int = 80

    def total(self) -> int:
        return self.wrapped.total() + self.wrap_cost


@dataclass
class Order:
    """Поведенческий шаблон Наблюдатель."""

    products: list[Product] = field(default_factory=list)
    observers: list[Callable[[str], None]] = field(default_factory=list)
    status: str = "новый"

    def subscribe(self, observer: Callable[[str], None]) -> None:
        self.observers.append(observer)

    def add(self, product: Product) -> None:
        self.products.append(product)

    def change_status(self, status: str) -> None:
        self.status = status
        for observer in self.observers:
            observer(status)

    def total(self, gift_wrap: bool = False) -> int:
        price: Price = BasePrice(sum(product.price for product in self.products))
        if gift_wrap:
            price = GiftWrap(price)
        return price.total()
