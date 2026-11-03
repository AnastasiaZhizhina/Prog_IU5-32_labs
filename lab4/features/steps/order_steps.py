"""Шаги BDD-фреймворка behave."""

from unittest.mock import Mock

from behave import given, when, then

from shop import Order, ProductFactory


@given("пустой заказ")
def step_empty_order(context):
    context.order = Order()
    context.gift_wrap = False
    context.observer = Mock()
    context.order.subscribe(context.observer)


@when('покупатель добавляет товар "{name}"')
def step_add_product(context, name):
    context.order.add(ProductFactory().create(name))


@when("выбирает подарочную упаковку")
def step_gift_wrap(context):
    context.gift_wrap = True


@when('статус заказа меняется на "{status}"')
def step_change_status(context, status):
    context.order.change_status(status)


@then("стоимость заказа равна {amount:d} рублям")
def step_total(context, amount):
    assert context.order.total(context.gift_wrap) == amount


@then('наблюдатель получает статус "{status}"')
def step_observer(context, status):
    context.observer.assert_called_once_with(status)
