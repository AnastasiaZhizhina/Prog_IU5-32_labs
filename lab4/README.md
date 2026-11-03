# Лабораторная работа №4 - проект для VS Code

Предметная область: заказ товаров. Реализованы три шаблона:

| Тип | Шаблон | Где используется |
| --- | --- | --- |
| Порождающий | Фабричный метод | `ProductFactory.create()` создает товар из каталога |
| Структурный | Декоратор | `GiftWrap` добавляет стоимость упаковки |
| Поведенческий | Наблюдатель | `Order.change_status()` уведомляет подписчиков |

## Запуск в VS Code

1. Откройте папку `lab4` через **File → Open Folder**.
2. Выберите установленный Python через **Python: Select Interpreter**.
3. В терминале VS Code выполните:

```powershell
python -m venv .venv
.\.venv\Scripts\Activate.ps1
python -m pip install -r requirements.txt
python main.py
python -m unittest discover -s tests -v
python -m behave
```

`unittest` — фреймворк для тестов в подходе TDD: тесты задают ожидаемое поведение. `behave` — BDD-фреймворк: сценарии написаны в `features/order.feature`. В обоих наборах используется `unittest.mock.Mock`; наблюдатель проверяется без реального внешнего сервиса.