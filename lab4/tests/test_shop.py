"""TDD: проверки ожидаемого поведения средствами unittest."""

import unittest
from unittest.mock import Mock

from shop import BasePrice, GiftWrap, Order, ProductFactory


class ShopTests(unittest.TestCase):
    def setUp(self) -> None:
        self.factory = ProductFactory()

    def test_factory_creates_product_from_catalog(self) -> None:
        product = self.factory.create("книга")
        self.assertEqual((product.name, product.price), ("книга", 500))

    def test_factory_rejects_unknown_product(self) -> None:
        with self.assertRaises(ValueError):
            self.factory.create("телефон")

    def test_decorator_adds_gift_wrap_cost(self) -> None:
        self.assertEqual(GiftWrap(BasePrice(500)).total(), 580)

    def test_order_calculates_both_totals(self) -> None:
        order = Order()
        order.add(self.factory.create("книга"))
        order.add(self.factory.create("ручка"))
        self.assertEqual(order.total(), 550)
        self.assertEqual(order.total(gift_wrap=True), 630)

    def test_observer_receives_status_with_mock(self) -> None:
        order = Order()
        observer = Mock()
        order.subscribe(observer)
        order.change_status("оплачен")
        observer.assert_called_once_with("оплачен")


if __name__ == "__main__":
    unittest.main()
