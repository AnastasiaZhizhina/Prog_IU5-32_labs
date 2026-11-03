from shop import Order, ProductFactory


def main() -> None:
    factory = ProductFactory()
    order = Order()
    order.subscribe(lambda status: print(f"Уведомление: статус заказа — {status}"))
    order.add(factory.create("книга"))
    order.add(factory.create("ручка"))

    print("Товары:", ", ".join(product.name for product in order.products))
    print("Сумма без упаковки:", order.total(), "руб.")
    print("Сумма с упаковкой:", order.total(gift_wrap=True), "руб.")
    order.change_status("оплачен")


if __name__ == "__main__":
    main()
