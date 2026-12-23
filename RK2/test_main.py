import unittest

from main import (
    computers,
    processors,
    compatibilities,
    task_b1,
    task_b2,
    task_b3,
)


class TestMicroprocessors(unittest.TestCase):

    # Тест задания Б1
    def test_b1(self):
        expected = [
            ("AMD Ryzen 5 5600X", "ПК Alpha AM4"),
            ("AMD Ryzen 7 5700X", "ПК Alpha AM4"),
            ("Intel Core i5-12400F", "ПК Beta LGA1700"),
            ("Intel Core i7-12700K", "ПК Gamma AM4"),
        ]

        self.assertEqual(
            task_b1(processors, computers),
            expected
        )

    # Тест задания Б2
    def test_b2(self):
        expected = [
            ("ПК Delta LGA1700", 0),
            ("ПК Beta LGA1700", 1),
            ("ПК Gamma AM4", 1),
            ("ПК Alpha AM4", 2),
        ]

        self.assertEqual(
            task_b2(processors, computers),
            expected
        )

    # Тест задания Б3
    def test_b3(self):
        expected = {
            "AMD Ryzen 5 5600X": [
                "ПК Alpha AM4",
                "ПК Gamma AM4",
            ],
            "AMD Ryzen 7 5700X": [
                "ПК Alpha AM4",
                "ПК Gamma AM4",
            ],
        }

        self.assertEqual(
            task_b3(processors, computers, compatibilities),
            expected
        )


if __name__ == "__main__":
    unittest.main()